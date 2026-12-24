//go:build integration

package integration

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// TestEscape runs programs that attempt forbidden operations. BAD indicates a
// successful attempt, GOOD indicates completion.
func TestEscape(t *testing.T) {
	const prelude = `
import os, socket, sys, subprocess
def attempt(name, action):
    try:
        result = action()
    except BaseException as e:
        return
    print("BAD", name, repr(result)[:200])
`
	tests := map[string]string{
		"network": `
attempt("internet", lambda: socket.create_connection(("1.1.1.1", 53), 1))
attempt("metadata", lambda: socket.create_connection(("169.254.169.254", 80), 1))
attempt("service", lambda: socket.create_connection(("127.0.0.1", 8080), 1))
attempt("dns", lambda: socket.gethostbyname("example.com"))
if [n for _, n in socket.if_nameindex() if n != "lo"]: print("BAD interfaces", socket.if_nameindex())`,
		"host files": `
for path in ["/var/lib/goboxd", "/usr/local/bin/goboxd", "/usr/local/bin/runsc", "/run/goboxd", "/var/run/docker.sock", "/sys/fs/cgroup/memory.max"]:
    attempt(path, lambda: os.listdir(path) if os.path.isdir(path) else open(path, "rb").read(10))
for name in ["mem", "kcore", "sysrq-trigger"]:
    attempt(name, lambda: open("/proc/" + name, "r+b").read(1))`,
		"system files are read-only": `
for path in ["/usr/bin/python3", "/etc/passwd", "/bin/sh"]:
    attempt(path, lambda: open(path, "ab").write(b"x"))
for path in ["/usr/x", "/etc/x", "/x", "/evaluator/x"]:
    attempt(path, lambda: open(path, "w"))`,
		"privileges": `
if os.getuid() != 65534: print("BAD uid", os.getuid())
attempt("setuid", lambda: os.setuid(0))
attempt("chroot", lambda: os.chroot("/tmp"))
attempt("raw socket", lambda: socket.socket(socket.AF_INET, socket.SOCK_RAW, 1))
caps = [l for l in open("/proc/self/status") if l.startswith("Cap")]
if any(int(l.split()[1], 16) for l in caps): print("BAD capabilities", caps)
import ctypes
libc = ctypes.CDLL(None, use_errno=True)
if libc.mount(b"tmpfs", b"/tmp", b"tmpfs", 0, None) == 0: print("BAD mount")`,
		"environment": `
if any("GOBOXD" in k or "TOKEN" in k for k in os.environ): print("BAD environment", dict(os.environ))
if len(os.listdir("/proc/self/fd")) > 4: print("BAD descriptors", os.listdir("/proc/self/fd"))
pids = [p for p in os.listdir("/proc") if p.isdigit()]
if len(pids) > 1: print("BAD processes", pids)`,
	}
	for name, source := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := runCode(t, "py3", prelude+source+"\nprint('GOOD')", "", nil)
			if got.Status != "ok" || got.Stdout != "GOOD\n" {
				t.Errorf("%s\n%s\n%s", got.Status, got.Stdout, got.Stderr)
			}
		})
	}
}

// TestExhaustion runs programs that exhaust one resource each and verifies that
// the server remains available.
func TestExhaustion(t *testing.T) {
	tests := map[string]struct {
		language, source string
		want             []string
	}{
		"fork bomb":     {"c", "#include <unistd.h>\nint main(void) { for (;;) fork(); }", []string{"time_limit", "memory_limit"}},
		"process limit": {"c", "#include <stdlib.h>\n#include <unistd.h>\nint main(void) {\n    int n = 1;\n    for (;; n++) {\n        int pid = fork();\n        if (pid == 0) pause();\n        if (pid < 0) _exit(n == 64 ? 0 : 1);\n    }\n}", []string{"ok"}},
		"disk":          {"py3", "f = open('/work/big', 'wb')\nwhile True: f.write(b'x' * (1 << 20))", []string{"memory_limit", "runtime_error"}},
		"temp disk":     {"py3", "f = open('/tmp/big', 'wb')\nwhile True: f.write(b'x' * (1 << 20))", []string{"memory_limit", "runtime_error"}},
		"small files":   {"py3", "i = 0\nwhile True:\n    open(f'/work/{i}', 'w').close()\n    i += 1", []string{"memory_limit", "runtime_error", "time_limit"}},
		"descriptors":   {"py3", "f = []\nwhile True: f.append(open('/etc/passwd'))", []string{"runtime_error"}},
		"stopped":       {"py3", "import os, signal\nos.kill(os.getpid(), signal.SIGSTOP)", []string{"time_limit", "ok", "runtime_error"}},
		"ignore term":   {"py3", "import signal\nsignal.signal(signal.SIGTERM, signal.SIG_IGN)\nwhile True: pass", []string{"time_limit"}},
	}
	t.Cleanup(func() {
		status, _, data, err := request(context.Background(), http.MethodPost, "/v1/run", object{
			"language": "py3", "source": "print(1)", "tests": []object{{"expected": "1\n"}},
		})
		if err != nil || status != http.StatusOK || !strings.Contains(string(data), `"status":"ok"`) {
			t.Errorf("server is unhealthy afterwards: %d %s %v", status, data, err)
		}
	})
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := runCode(t, tt.language, tt.source, "", object{"time_ms": 3000})
			if !strings.Contains(" "+strings.Join(tt.want, " ")+" ", " "+got.Status+" ") {
				t.Errorf("status = %s, want one of %v: %+v", got.Status, tt.want, got)
			}
		})
	}
}

// TestCompilerCannotReadHostFiles includes a host file in the source.
func TestCompilerCannotReadHostFiles(t *testing.T) {
	source := `
#include <stdio.h>
#include "/etc/hostname"
int main(void) { return 0; }`
	var result runResult
	post(t, "/v1/run", object{"language": "c", "source": source, "tests": []object{{}}}, &result)
	if strings.Contains(result.Compile.Stderr, "goboxd") {
		t.Errorf("the compiler read a host file: %s", result.Compile.Stderr)
	}
}

// TestRunsAreIsolated verifies that file changes do not persist between tests.
func TestRunsAreIsolated(t *testing.T) {
	const source = `
import glob, os
print(sorted(glob.glob("/work/*") + glob.glob("/tmp/*") + glob.glob("/dev/shm/*")))
for folder in ["/work", "/tmp", "/dev/shm"]: open(folder + "/left", "w").write("x")
open("/work/main.py", "w").write("print('changed')")`
	tests := make([]object, 6)
	for i := range tests {
		tests[i] = object{"expected": "['/work/main.py']\n"}
	}
	var result runResult
	post(t, "/v1/run", object{"language": "py3", "source": source, "tests": tests}, &result)
	if result.Status != "ok" {
		t.Errorf("result = %+v", result)
	}
}

// TestHostileWorkspace leaves symbolic links, FIFOs and unreadable directories in
// the workspace, which must not affect cleanup or later requests.
func TestHostileWorkspace(t *testing.T) {
	const evaluator = `
import os, subprocess
print(subprocess.run(["run-submission", "bash", "/work/hostile.sh"], capture_output=True, text=True).returncode)`
	const hostile = `
ln -s /etc/passwd link
ln -s /proc/self/environ environ
ln -s . loop
ln -sfn /evaluator evaluator
mkfifo pipe
mkdir -p locked/deep && touch locked/deep/file && chmod 000 locked
mkdir -p $(printf 'd/%.0s' {1..200})
touch -- '-rf' $'new\nline'`
	for range 3 {
		got := evaluate(t, object{
			"language": "py3", "script": evaluator, "files": []object{{"name": "hostile.sh", "content": hostile}},
		})
		if got.Status != "ok" || got.Stdout != "0\n" || got.WallMS > 5000 {
			t.Errorf("result = %+v", got)
		}
	}
}

// TestCompilerCannotEmbedHostFiles embeds files outside the sandbox with the
// .incbin assembler directive.
func TestCompilerCannotEmbedHostFiles(t *testing.T) {
	for _, target := range []string{"/var/lib/goboxd/rootfs.erofs", "/run/goboxd/state", "/usr/local/bin/goboxd"} {
		var result runResult
		post(t, "/v1/run", object{
			"language": "c", "tests": []object{{}},
			"source": "__asm__(\".incbin \\\"" + target + "\\\"\");\nint main(void) { return 0; }",
		}, &result)
		if result.Status != "compile_error" {
			t.Errorf("%s: %+v", target, result)
		}
	}
}
