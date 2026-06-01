package runner

import (
	"context"
	"testing"

	"github.com/BriefJarl/goboxd-sandbox/internal/sandbox"
)

func TestCompareAccepted(t *testing.T) {
	result := sandbox.ExecutionResult{
		Stdout: "hello",
	}

	status := CompareOutput(result, "hello")

	if status != "accepted" {
		t.Fatalf("expected accepted, got %s", status)
	}
}

func TestCompareWrongOutput(t *testing.T) {
	result := sandbox.ExecutionResult{
		Stdout: "wrong",
	}

	status := CompareOutput(result, "hello")

	if status != "wrong_output" {
		t.Fatalf("expected wrong_output, got %s", status)
	}
}

func TestCompareRuntimeError(t *testing.T) {
	result := sandbox.ExecutionResult{
		Err:    context.DeadlineExceeded,
		Stderr: "Traceback",
	}

	status := CompareOutput(result, "hello")

	if status != "runtime_error" {
		t.Fatalf("expected runtime_error, got %s", status)
	}
}

func TestCompareTimeExceeded(t *testing.T) {
	result := sandbox.ExecutionResult{
		TimedOut: true,
		Err:      context.DeadlineExceeded,
	}

	status := CompareOutput(result, "hello")

	if status != "time_exceeded" {
		t.Fatalf("expected time_exceeded, got %s", status)
	}
}
