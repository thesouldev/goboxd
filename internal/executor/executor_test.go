package executor

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

func skipIfMissing(t *testing.T, bin string) {
	t.Helper()
	if _, err := exec.LookPath(bin); err != nil {
		t.Skipf("%s not found, skipping", bin)
	}
}

func TestExecute_PythonHello(t *testing.T) {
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
	resp := Execute(context.Background(), "brainfuck", `+.`)
	if resp.ExitCode != 1 || resp.Error == "" {
		t.Fatalf("expected error for unsupported language, got exit=%d err=%q", resp.ExitCode, resp.Error)
	}
}

func TestExecute_SyntaxError(t *testing.T) {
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
	skipIfMissing(t, "python3")
	resp := Execute(context.Background(), "PYTHON", `print("ok")`)
	if resp.ExitCode != 0 {
		t.Fatalf("exit %d for uppercase language name", resp.ExitCode)
	}
}

func TestSupportedLanguages(t *testing.T) {
	if n := len(SupportedLanguages()); n < 6 {
		t.Errorf("got %d languages, want >= 6", n)
	}
}

func TestIsSupported(t *testing.T) {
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
