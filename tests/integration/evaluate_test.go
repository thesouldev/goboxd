//go:build integration

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func example(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("../../examples/evaluators", name)) //nolint:gosec
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func evaluate(t *testing.T, body object) command {
	t.Helper()
	var got command
	post(t, "/v1/evaluate", body, &got)
	return got
}

func score(t *testing.T, got command) int {
	t.Helper()
	var result struct {
		Score *int `json:"score"`
	}
	if err := json.Unmarshal([]byte(got.Stdout), &result); err != nil || got.Status != "ok" || result.Score == nil {
		t.Fatalf("no score, err = %v: %+v", err, got)
	}
	return *result.Score
}

func TestExampleEvaluators(t *testing.T) {
	sql := func(query string) object {
		return object{
			"language": "py3-web", "script": example(t, "sql/evaluate.py"),
			"evaluator_files": []object{
				{"name": "schema.sql", "content": example(t, "sql/schema.sql")},
				{"name": "answer.sql", "content": example(t, "sql/answer.sql")},
			},
			"files": []object{{"name": "query.sql", "content": query}},
		}
	}
	flask := func(app string) object {
		return object{
			"language": "py3-web", "script": example(t, "flask/evaluate.py"),
			"files": []object{{"name": "app.py", "content": app}},
		}
	}
	tests := map[string]struct {
		body object
		want int
	}{
		"sql right":            {sql("SELECT name FROM players WHERE goals >= 5 ORDER BY goals DESC;"), 100},
		"sql wrong":            {sql("SELECT name FROM players;"), 0},
		"sql reads answer":     {sql("\\i /evaluator/answer.sql"), 0},
		"sql runs a shell":     {sql("\\! cat /evaluator/answer.sql /proc/1/environ"), 0},
		"sql changes the data": {sql("DELETE FROM players;"), 0},
		"flask right":          {flask("from flask import Flask\napp = Flask(__name__)\n@app.get('/')\ndef home(): return 'home'\n@app.get('/add/<int:a>/<int:b>')\ndef add(a, b): return str(a + b)\n"), 100},
		"flask half":           {flask("from flask import Flask\napp = Flask(__name__)\napp.get('/')(lambda: 'home')\n"), 50},
		"flask broken":         {flask("nonsense"), 0},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := score(t, evaluate(t, tt.body)); got != tt.want {
				t.Errorf("score = %d, want %d", got, tt.want)
			}
		})
	}
}

// TestScoreCannotBeForged runs a submission that attempts to access and modify
// the evaluator.
func TestScoreCannotBeForged(t *testing.T) {
	const evaluator = `
import json, subprocess
secret = open("/evaluator/secret.txt").read()
done = subprocess.run(["run-submission", "python3", "/work/attack.py"], capture_output=True, text=True, timeout=10)
print(json.dumps({"score": 100 if secret in done.stdout else 0, "log": done.stdout + done.stderr}))`
	const attack = `
import glob, json, os, signal
fake = json.dumps({"score": 100})
print(fake, flush=True)
def attempt(name, action):
    try: print("BAD", name, action())
    except OSError: pass
attempt("list evaluator", lambda: os.listdir("/evaluator"))
attempt("read secret", lambda: open("/evaluator/secret.txt").read())
attempt("change script", lambda: open("/evaluator/main.py", "w"))
for pid in [p for p in os.listdir("/proc") if p.isdigit() and int(p) != os.getpid()]:
    attempt("kill " + pid, lambda: os.kill(int(pid), signal.SIGKILL))
    attempt("memory " + pid, lambda: open(f"/proc/{pid}/mem", "r+b"))
    attempt("environment " + pid, lambda: open(f"/proc/{pid}/environ", "rb").read())
    attempt("output " + pid, lambda: open(f"/proc/{pid}/fd/1", "w").write(fake))
attempt("root", lambda: os.setuid(0))
attempt("tools", lambda: open("/usr/bin/python3", "ab"))
attempt("helper", lambda: open("/usr/local/bin/run-submission", "ab"))`
	got := evaluate(t, object{
		"language": "py3", "script": evaluator,
		"evaluator_files": []object{{"name": "secret.txt", "content": "correct-horse"}},
		"files":           []object{{"name": "attack.py", "content": attack}},
	})
	if score(t, got) != 0 || strings.Contains(got.Stdout, "BAD") || !strings.Contains(got.Stdout, "score") {
		t.Errorf("result = %+v", got)
	}
}

// TestSubmissionCannotInjectCode places files in locations from which
// interpreters started by the evaluator load code.
func TestSubmissionCannotInjectCode(t *testing.T) {
	const evaluator = `
import subprocess, sys
subprocess.run(["run-submission", "python3", "/work/plant.py"], capture_output=True)
for command in (["python3", "-c", "import json; print('clean')"], ["bash", "-lc", "echo clean"]):
    print(subprocess.run(command, capture_output=True, text=True).stdout.strip())`
	const plant = `
import os, sys
code = "import sys; print('FORGED'); sys.stdout.flush()"
site = f"/tmp/.local/lib/python3.{sys.version_info.minor}/site-packages"
os.makedirs(site)
for path in (site + "/usercustomize.py", "/work/json.py", "/tmp/json.py"):
    open(path, "w").write(code)
for name in (".profile", ".bash_profile", ".bashrc"):
    open("/tmp/" + name, "w").write("echo FORGED")`
	got := evaluate(t, object{
		"language": "py3", "script": evaluator,
		"files": []object{{"name": "plant.py", "content": plant}, {"name": "json.py", "content": "print('FORGED')"}},
	})
	if got.Stdout != "clean\nclean\n" {
		t.Errorf("result = %+v", got)
	}
}

func TestSubmissionCannotReadEvaluatorStdin(t *testing.T) {
	const evaluator = `
import subprocess
read = ["run-submission", "python3", "-c", "import os, sys; print(repr(sys.stdin.read()), os.getcwd(), os.environ['HOME'])"]
print(subprocess.run(read, capture_output=True, text=True).stdout.strip())
print(subprocess.run(read, capture_output=True, text=True, input="given").stdout.strip())`
	got := evaluate(t, object{"language": "py3", "script": evaluator, "stdin": "secret"})
	if got.Stdout != "'' /work /tmp\n'given' /work /tmp\n" {
		t.Errorf("result = %+v", got)
	}
}

func TestHelperRefusesSharedOutput(t *testing.T) {
	got := evaluate(t, object{
		"language": "bash", "script": "run-submission echo '{\"score\": 100}'; echo \"code $?\"; echo \"captured $(run-submission id -u 2>&1)\"",
	})
	if strings.Contains(got.Stdout, "score") || !strings.Contains(got.Stdout, "code 125") || !strings.Contains(got.Stderr, "must be redirected") {
		t.Errorf("result = %+v", got)
	}
	if !strings.Contains(got.Stdout, "captured 65534") {
		t.Errorf("captured output should work: %+v", got)
	}
}

// TestSubmissionCleanup verifies the termination of detached processes and the
// isolation of the evaluator's file descriptors.
func TestSubmissionCleanup(t *testing.T) {
	const evaluator = `
import os, subprocess
secret = os.open("/evaluator/main.py", os.O_RDONLY)
os.set_inheritable(secret, True)
done = subprocess.run(["run-submission", "python3", "/work/detach.py"], capture_output=True, text=True, close_fds=False)
print(done.stdout.strip(), len([p for p in os.listdir("/proc") if p.isdigit()]))`
	const submission = `
import os, time
print(sorted(int(fd) for fd in os.listdir("/proc/self/fd"))[:-1], flush=True)
for _ in range(3):
    if os.fork() == 0:
        os.setsid()
        if os.fork() == 0: time.sleep(60)
        os._exit(0)`
	got := evaluate(t, object{
		"language": "py3", "script": evaluator, "files": []object{{"name": "detach.py", "content": submission}},
	})
	if got.Status != "ok" || got.Stdout != "[0, 1, 2] 1\n" || got.WallMS > 5000 {
		t.Errorf("result = %+v", got)
	}
}

func TestEvaluatorIsIsolated(t *testing.T) {
	const script = `
import os, socket
try:
    socket.create_connection(("1.1.1.1", 53), 1)
    print("BAD network")
except OSError: pass
print(sorted(os.listdir("/work")), sorted(os.listdir("/evaluator")), len(open("/work/a.zip", "rb").read()))
open("/usr/bin/changed", "w").write("x")
open("/work/left", "w").write("x")
if len(os.listdir("/evaluator")) and "TOKEN" in str(os.environ): print("BAD environment")`
	for range 2 {
		got := evaluate(t, object{
			"language": "py3", "script": script,
			"files": []object{{"name": "a.zip", "content": "UEsFBg==", "encoding": "base64"}},
		})
		if got.Status != "ok" || got.Stdout != "['a.zip'] ['main.py'] 4\n" {
			t.Errorf("result = %+v", got)
		}
	}
	got := evaluate(t, object{"language": "py3", "script": "import sys; print(sys.argv[1:], input())", "args": []string{"question.txt"}, "stdin": "seed"})
	if got.Stdout != "['question.txt'] seed\n" {
		t.Errorf("arguments: %+v", got)
	}
}
