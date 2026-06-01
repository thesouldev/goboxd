package runner

import (
	"testing"

	"github.com/thesouldev/goboxd/internal/language"
	"github.com/thesouldev/goboxd/internal/models"
)

func makeDefaultLimits() language.Limits {
	return language.Limits{
		WallTimeS:    10,
		MemoryKB:     262144,
		MaxProcesses: 64,
	}
}

func TestTruncate_NoTruncation(t *testing.T) {
	input := "hello world"
	result := truncate(input, 100)
	if result != input {
		t.Errorf("expected %q, got %q", input, result)
	}
}

func TestTruncate_ExactLimit(t *testing.T) {
	input := "hello"
	result := truncate(input, 5)
	if result != input {
		t.Errorf("expected %q, got %q", input, result)
	}
}

func TestTruncate_TruncatesLongOutput(t *testing.T) {
	input := "hello world, this is a long string"
	result := truncate(input, 10)
	if len(result) < 10 {
		t.Error("truncated result is too short")
	}
	expected := "hello worl\n... [truncated]"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestBuildCommand_NoPlaceholders(t *testing.T) {
	template := []string{"echo", "hello"}
	cmd := buildCommand(template, "source.py", "")
	if len(cmd) != 2 || cmd[0] != "echo" || cmd[1] != "hello" {
		t.Errorf("unexpected command: %v", cmd)
	}
}

func TestBuildCommand_SourcePlaceholder(t *testing.T) {
	template := []string{"python3", "{source}"}
	cmd := buildCommand(template, "main.py", "")
	if len(cmd) != 2 || cmd[1] != "main.py" {
		t.Errorf("expected 'main.py', got %q", cmd[1])
	}
}

func TestBuildCommand_ArtifactPlaceholder(t *testing.T) {
	template := []string{"g++", "-o", "{artifact}", "{source}"}
	cmd := buildCommand(template, "main.cpp", "main")
	if len(cmd) != 4 {
		t.Fatalf("expected 4 args, got %d", len(cmd))
	}
	if cmd[2] != "main" {
		t.Errorf("expected artifact 'main', got %q", cmd[2])
	}
	if cmd[3] != "main.cpp" {
		t.Errorf("expected source 'main.cpp', got %q", cmd[3])
	}
}

func TestBuildCommand_DoesNotMutateTemplate(t *testing.T) {
	template := []string{"python3", "{source}"}
	_ = buildCommand(template, "main.py", "")
	if template[1] != "{source}" {
		t.Error("buildCommand mutated the template")
	}
}

func TestResolveLimits_NoOverrides(t *testing.T) {
	defaults := makeDefaultLimits()
	result := resolveLimits(defaults, nil)
	if result != defaults {
		t.Error("expected defaults when no overrides")
	}
}

func TestResolveLimits_WithOverrides(t *testing.T) {
	defaults := makeDefaultLimits()
	wallTime := 3
	opts := &models.StepOpts{
		Limits: &models.LimitsOpts{
			WallTimeS: &wallTime,
		},
	}
	result := resolveLimits(defaults, opts)
	if result.WallTimeS != 3 {
		t.Errorf("expected wall_time_s 3, got %d", result.WallTimeS)
	}
	// Unset fields should keep defaults
	if result.MemoryKB != defaults.MemoryKB {
		t.Errorf("expected memory_kb %d, got %d", defaults.MemoryKB, result.MemoryKB)
	}
}

func TestLimitedBuffer_UnderLimit(t *testing.T) {
	lb := &limitedBuffer{maxBytes: 100}
	n, err := lb.Write([]byte("hello"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 5 {
		t.Errorf("expected 5 bytes written, got %d", n)
	}
	if lb.String() != "hello" {
		t.Errorf("expected 'hello', got %q", lb.String())
	}
}

func TestLimitedBuffer_AtLimit(t *testing.T) {
	lb := &limitedBuffer{maxBytes: 5}
	lb.Write([]byte("hello"))
	// Writing more should silently discard
	n, err := lb.Write([]byte(" world"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 6 {
		t.Errorf("expected reported 6 bytes, got %d", n)
	}
	if lb.String() != "hello" {
		t.Errorf("expected 'hello', got %q", lb.String())
	}
}

func TestLimitedBuffer_Truncates(t *testing.T) {
	lb := &limitedBuffer{maxBytes: 3}
	lb.Write([]byte("hello"))
	if lb.String() != "hel" {
		t.Errorf("expected 'hel', got %q", lb.String())
	}
}

func TestAppendLine_EmptyBase(t *testing.T) {
	result := appendLine("", "error message")
	if result != "error message" {
		t.Errorf("expected 'error message', got %q", result)
	}
}

func TestAppendLine_NonEmptyBase(t *testing.T) {
	result := appendLine("first line", "second line")
	if result != "first line\nsecond line" {
		t.Errorf("expected 'first line\\nsecond line', got %q", result)
	}
}
