package executor

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

// These tests invoke real compilers/interpreters and are expected to run
// inside the Docker tools container (make test) where all runtimes are
// installed. Individual tests are skipped on hosts missing the required binary.

func skipIfMissing(t *testing.T, binary string) {
	t.Helper()
	if _, err := exec.LookPath(binary); err != nil {
		t.Skipf("skipping: %s not found on PATH", binary)
	}
}

func TestExecute_PythonHelloWorld(t *testing.T) {
	skipIfMissing(t, "python3")
	resp := Execute(context.Background(), "python", `print("hello world")`)
	if resp.ExitCode != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr: %s, error: %s)", resp.ExitCode, resp.Stderr, resp.Error)
	}
	if got := resp.Stdout; got != "hello world\n" {
		t.Errorf("stdout = %q, want %q", got, "hello world\n")
	}
}

func TestExecute_BashEcho(t *testing.T) {
	skipIfMissing(t, "bash")
	resp := Execute(context.Background(), "bash", `echo "hello bash"`)
	if resp.ExitCode != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr: %s, error: %s)", resp.ExitCode, resp.Stderr, resp.Error)
	}
	if got := resp.Stdout; got != "hello bash\n" {
		t.Errorf("stdout = %q, want %q", got, "hello bash\n")
	}
}

func TestExecute_CHelloWorld(t *testing.T) {
	skipIfMissing(t, "gcc")
	code := `#include <stdio.h>
int main() {
    printf("hello c");
    return 0;
}
`
	resp := Execute(context.Background(), "c", code)
	if resp.ExitCode != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr: %s, error: %s)", resp.ExitCode, resp.Stderr, resp.Error)
	}
	if got := resp.Stdout; got != "hello c" {
		t.Errorf("stdout = %q, want %q", got, "hello c")
	}
}

func TestExecute_UnsupportedLanguage(t *testing.T) {
	resp := Execute(context.Background(), "brainfuck", `++++++++++.`)
	if resp.ExitCode != 1 {
		t.Fatalf("expected exit code 1 for unsupported language, got %d", resp.ExitCode)
	}
	if resp.Error == "" {
		t.Error("expected a non-empty error for unsupported language")
	}
}

func TestExecute_PythonSyntaxError(t *testing.T) {
	skipIfMissing(t, "python3")
	resp := Execute(context.Background(), "python", `def f(`)
	if resp.ExitCode == 0 {
		t.Fatal("expected non-zero exit code for syntax error")
	}
	if resp.Stderr == "" {
		t.Error("expected stderr to contain the syntax error")
	}
}

func TestExecute_Timeout(t *testing.T) {
	skipIfMissing(t, "python3")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	resp := Execute(ctx, "python", `
import time
while True:
    time.sleep(1)
`)
	if resp.ExitCode != 124 {
		t.Fatalf("expected exit code 124 (timeout), got %d", resp.ExitCode)
	}
	if resp.Error != "execution timed out" {
		t.Errorf("error = %q, want %q", resp.Error, "execution timed out")
	}
}

func TestExecute_CaseInsensitive(t *testing.T) {
	skipIfMissing(t, "python3")
	resp := Execute(context.Background(), "PYTHON", `print("upper")`)
	if resp.ExitCode != 0 {
		t.Fatalf("expected exit code 0 for case-insensitive lookup, got %d (error: %s)", resp.ExitCode, resp.Error)
	}
}

func TestSupportedLanguages(t *testing.T) {
	langs := SupportedLanguages()
	if len(langs) < 6 {
		t.Errorf("expected at least 6 languages, got %d", len(langs))
	}
}

func TestIsSupported(t *testing.T) {
	if !IsSupported("python") {
		t.Error("python should be supported")
	}
	if IsSupported("brainfuck") {
		t.Error("brainfuck should not be supported")
	}
}
