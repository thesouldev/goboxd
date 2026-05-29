package executor

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// loadTestConfig writes a temporary languages.yaml and loads it.
func loadTestConfig(t *testing.T) {
	t.Helper()
	config := `
languages:
  python:
    extension: ".py"
    run: ["python3", "{file}"]
  bash:
    extension: ".sh"
    run: ["bash", "{file}"]
  node:
    extension: ".js"
    run: ["node", "{file}"]
  c:
    extension: ".c"
    compile: ["gcc", "-o", "{out}", "{file}"]
    run: ["{out}"]
  cpp:
    extension: ".cpp"
    compile: ["g++", "-o", "{out}", "{file}"]
    run: ["{out}"]
  java:
    extension: ".java"
    filename: "Main.java"
    compile: ["javac", "{file}"]
    run: ["java", "-cp", "{dir}", "Main"]
`
	dir := t.TempDir()
	path := filepath.Join(dir, "languages.yaml")
	if err := os.WriteFile(path, []byte(config), 0644); err != nil {
		t.Fatal(err)
	}
	if err := LoadConfig(path); err != nil {
		t.Fatal(err)
	}
}

func skipIfMissing(t *testing.T, bin string) {
	t.Helper()
	if _, err := exec.LookPath(bin); err != nil {
		t.Skipf("%s not found, skipping", bin)
	}
}

func TestLoadConfig(t *testing.T) {
	loadTestConfig(t)
	if n := len(SupportedLanguages()); n != 6 {
		t.Errorf("got %d languages, want 6", n)
	}
}

func TestLoadConfig_InvalidPath(t *testing.T) {
	err := LoadConfig("/does/not/exist.yaml")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLoadConfig_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	os.WriteFile(path, []byte("not: [valid: yaml: {{"), 0644)
	err := LoadConfig(path)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestLoadConfig_EmptyLanguages(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.yaml")
	os.WriteFile(path, []byte("languages:"), 0644)
	err := LoadConfig(path)
	if err == nil {
		t.Fatal("expected error for empty languages")
	}
}

func TestExecute_PythonHello(t *testing.T) {
	loadTestConfig(t)
	skipIfMissing(t, "python3")
	resp := Execute(context.Background(), "python", `print("hello world")`)
	if resp.ExitCode != 0 {
		t.Fatalf("exit %d: stderr=%q err=%q", resp.ExitCode, resp.Stderr, resp.Error)
	}
	if resp.Stdout != "hello world\n" {
		t.Errorf("stdout = %q, want %q", resp.Stdout, "hello world\n")
	}
}

func TestExecute_BashEcho(t *testing.T) {
	loadTestConfig(t)
	skipIfMissing(t, "bash")
	resp := Execute(context.Background(), "bash", `echo "hello bash"`)
	if resp.ExitCode != 0 {
		t.Fatalf("exit %d: stderr=%q err=%q", resp.ExitCode, resp.Stderr, resp.Error)
	}
	if resp.Stdout != "hello bash\n" {
		t.Errorf("stdout = %q, want %q", resp.Stdout, "hello bash\n")
	}
}

func TestExecute_CHello(t *testing.T) {
	loadTestConfig(t)
	skipIfMissing(t, "gcc")
	code := "#include <stdio.h>\nint main() { printf(\"hello c\"); return 0; }\n"
	resp := Execute(context.Background(), "c", code)
	if resp.ExitCode != 0 {
		t.Fatalf("exit %d: stderr=%q err=%q", resp.ExitCode, resp.Stderr, resp.Error)
	}
	if resp.Stdout != "hello c" {
		t.Errorf("stdout = %q, want %q", resp.Stdout, "hello c")
	}
}

func TestExecute_UnsupportedLanguage(t *testing.T) {
	loadTestConfig(t)
	resp := Execute(context.Background(), "brainfuck", `+.`)
	if resp.ExitCode != 1 || resp.Error == "" {
		t.Fatalf("expected error for unsupported language, got exit=%d err=%q", resp.ExitCode, resp.Error)
	}
}

func TestExecute_SyntaxError(t *testing.T) {
	loadTestConfig(t)
	skipIfMissing(t, "python3")
	resp := Execute(context.Background(), "python", `def f(`)
	if resp.ExitCode == 0 {
		t.Fatal("expected non-zero exit for syntax error")
	}
	if resp.Stderr == "" {
		t.Error("expected stderr output")
	}
}

func TestExecute_Timeout(t *testing.T) {
	loadTestConfig(t)
	skipIfMissing(t, "python3")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	resp := Execute(ctx, "python", "import time\nwhile True: time.sleep(1)")
	if resp.ExitCode != 124 {
		t.Fatalf("exit = %d, want 124", resp.ExitCode)
	}
	if resp.Error != "execution timed out" {
		t.Errorf("error = %q, want %q", resp.Error, "execution timed out")
	}
}

func TestExecute_CaseInsensitive(t *testing.T) {
	loadTestConfig(t)
	skipIfMissing(t, "python3")
	resp := Execute(context.Background(), "PYTHON", `print("ok")`)
	if resp.ExitCode != 0 {
		t.Fatalf("exit %d for uppercase language name", resp.ExitCode)
	}
}

func TestIsSupported(t *testing.T) {
	loadTestConfig(t)
	tests := []struct {
		lang string
		want bool
	}{
		{"python", true},
		{"c", true},
		{"brainfuck", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := IsSupported(tt.lang); got != tt.want {
			t.Errorf("IsSupported(%q) = %v, want %v", tt.lang, got, tt.want)
		}
	}
}

func TestCheckRuntimes(t *testing.T) {
	loadTestConfig(t)
	statuses := CheckRuntimes()
	if len(statuses) != 6 {
		t.Errorf("got %d statuses, want 6", len(statuses))
	}
	for _, s := range statuses {
		if s.Language == "" {
			t.Error("status has empty language name")
		}
		if s.Runtime == "" {
			t.Error("status has empty runtime name")
		}
	}
}
