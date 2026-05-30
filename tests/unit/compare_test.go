package runner_test

import (
	"testing"

	"github.com/thesouldev/goboxd/internal/runner"
	"github.com/thesouldev/goboxd/internal/sandbox"
)

// TestClassify verifies all status mappings without requiring nsjail.
func TestClassify(t *testing.T) {
	cases := []struct {
		name     string
		result   sandbox.Result
		expected string
		want     string
	}{
		{
			name:     "accepted exact match",
			result:   sandbox.Result{ExitCode: 0, Stdout: []byte("hello\n")},
			expected: "hello\n",
			want:     runner.StatusAccepted,
		},
		{
			name:     "wrong output",
			result:   sandbox.Result{ExitCode: 0, Stdout: []byte("HI\n")},
			expected: "hi\n",
			want:     runner.StatusWrongOutput,
		},
		{
			name:     "whitespace mismatch trailing newline",
			result:   sandbox.Result{ExitCode: 0, Stdout: []byte("hello\n")},
			expected: "hello",
			want:     runner.StatusWhitespaceMismatch,
		},
		{
			name:     "whitespace mismatch extra spaces",
			result:   sandbox.Result{ExitCode: 0, Stdout: []byte("hello   world\n")},
			expected: "hello world",
			want:     runner.StatusWhitespaceMismatch,
		},
		{
			name:     "runtime error nonzero exit",
			result:   sandbox.Result{ExitCode: 1, Stdout: []byte("")},
			expected: "anything",
			want:     runner.StatusRuntimeError,
		},
		{
			name:     "time exceeded",
			result:   sandbox.Result{ExitCode: 109, TimedOut: true},
			expected: "",
			want:     runner.StatusTimeExceeded,
		},
		{
			name:     "memory exceeded",
			result:   sandbox.Result{OOM: true, ExitCode: 137},
			expected: "",
			want:     runner.StatusMemoryExceeded,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ExportedClassify(tc.result, tc.expected)
			if got != tc.want {
				t.Errorf("classify(%+v, %q) = %q, want %q", tc.result, tc.expected, got, tc.want)
			}
		})
	}
}

// ExportedClassify calls the internal classify function via the exported test hook.
// We add a test export in runner package.
func ExportedClassify(res sandbox.Result, expected string) string {
	return runner.ClassifyForTest(res, expected)
}
