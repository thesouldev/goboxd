package runner

import "testing"

func TestBuildStatusFromCommand(t *testing.T) {
	tests := []struct {
		name   string
		result commandResult
		want   string
	}{
		{
			name: "success",
			result: commandResult{
				exitCode: 0,
			},
			want: BuildStatusOK,
		},
		{
			name: "non zero exit",
			result: commandResult{
				exitCode: 1,
			},
			want: BuildStatusFailed,
		},
		{
			name: "timeout",
			result: commandResult{
				timedOut: true,
			},
			want: BuildStatusFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := buildStatusFromCommand(tt.result); got != tt.want {
				t.Fatalf("buildStatusFromCommand() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTestStatusFromCommand(t *testing.T) {
	tests := []struct {
		name           string
		result         commandResult
		expectedStdout string
		want           string
	}{
		{
			name: "accepted",
			result: commandResult{
				stdout:   "ok\n",
				exitCode: 0,
			},
			expectedStdout: "ok\n",
			want:           TestStatusAccepted,
		},
		{
			name: "wrong output",
			result: commandResult{
				stdout:   "no\n",
				exitCode: 0,
			},
			expectedStdout: "ok\n",
			want:           TestStatusWrongOutput,
		},
		{
			name: "truncated output",
			result: commandResult{
				stdout:          "ok\n",
				stdoutTruncated: true,
				exitCode:        0,
			},
			expectedStdout: "ok\n",
			want:           TestStatusWrongOutput,
		},
		{
			name: "runtime error",
			result: commandResult{
				exitCode: 2,
			},
			expectedStdout: "ok\n",
			want:           TestStatusRuntimeError,
		},
		{
			name: "timeout",
			result: commandResult{
				timedOut: true,
			},
			expectedStdout: "ok\n",
			want:           TestStatusTimeExceeded,
		},
		{
			name: "timeout wins over runtime error",
			result: commandResult{
				timedOut: true,
				exitCode: 2,
			},
			expectedStdout: "ok\n",
			want:           TestStatusTimeExceeded,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := testStatusFromCommand(tt.result, tt.expectedStdout); got != tt.want {
				t.Fatalf("testStatusFromCommand() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTopLevelStatus(t *testing.T) {
	tests := []struct {
		name  string
		build BuildResult
		tests []TestResult
		want  string
	}{
		{
			name:  "all accepted",
			build: BuildResult{Status: BuildStatusOK},
			tests: []TestResult{
				{Status: TestStatusAccepted},
				{Status: TestStatusAccepted},
			},
			want: TopLevelStatusAccepted,
		},
		{
			name:  "build failed",
			build: BuildResult{Status: BuildStatusFailed},
			tests: []TestResult{
				{Status: TestStatusNotExecuted},
			},
			want: TopLevelStatusBuildFailed,
		},
		{
			name:  "build internal error",
			build: BuildResult{Status: BuildStatusInternalError},
			tests: []TestResult{
				{Status: TestStatusNotExecuted},
			},
			want: TopLevelStatusInternalError,
		},
		{
			name:  "wrong output",
			build: BuildResult{Status: BuildStatusOK},
			tests: []TestResult{
				{Status: TestStatusAccepted},
				{Status: TestStatusWrongOutput},
			},
			want: TopLevelStatusWrongOutput,
		},
		{
			name:  "whitespace mismatch",
			build: BuildResult{Status: BuildStatusOK},
			tests: []TestResult{
				{Status: TestStatusWhitespaceMismatch},
			},
			want: TopLevelStatusWhitespaceMismatch,
		},
		{
			name:  "time exceeded",
			build: BuildResult{Status: BuildStatusOK},
			tests: []TestResult{
				{Status: TestStatusTimeExceeded},
			},
			want: TopLevelStatusTimeExceeded,
		},
		{
			name:  "memory exceeded",
			build: BuildResult{Status: BuildStatusOK},
			tests: []TestResult{
				{Status: TestStatusMemoryExceeded},
			},
			want: TopLevelStatusMemoryExceeded,
		},
		{
			name:  "runtime error",
			build: BuildResult{Status: BuildStatusOK},
			tests: []TestResult{
				{Status: TestStatusRuntimeError},
			},
			want: TopLevelStatusRuntimeError,
		},
		{
			name:  "test internal error",
			build: BuildResult{Status: BuildStatusOK},
			tests: []TestResult{
				{Status: TestStatusInternalError},
			},
			want: TopLevelStatusInternalError,
		},
		{
			name:  "first non accepted wins",
			build: BuildResult{Status: BuildStatusOK},
			tests: []TestResult{
				{Status: TestStatusAccepted},
				{Status: TestStatusRuntimeError},
				{Status: TestStatusWrongOutput},
			},
			want: TopLevelStatusRuntimeError,
		},
		{
			name:  "unknown build status",
			build: BuildResult{Status: "mystery"},
			tests: []TestResult{
				{Status: TestStatusAccepted},
			},
			want: TopLevelStatusInternalError,
		},
		{
			name:  "unexpected not executed without build failure",
			build: BuildResult{Status: BuildStatusOK},
			tests: []TestResult{
				{Status: TestStatusNotExecuted},
			},
			want: TopLevelStatusInternalError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := topLevelStatus(tt.build, tt.tests); got != tt.want {
				t.Fatalf("topLevelStatus() = %q, want %q", got, tt.want)
			}
		})
	}
}
