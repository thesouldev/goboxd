package runner

const (
	BuildStatusOK            = "ok"
	BuildStatusFailed        = "failed"
	BuildStatusInternalError = "internal_error"

	TestStatusAccepted               = "accepted"
	TestStatusWrongOutput            = "wrong_output"
	TestStatusWhitespaceMismatch     = "output_whitespace_mismatch"
	TestStatusTimeExceeded           = "time_exceeded"
	TestStatusMemoryExceeded         = "memory_exceeded"
	TestStatusRuntimeError           = "runtime_error"
	TestStatusNotExecuted            = "not_executed"
	TestStatusInternalError          = "internal_error"
	TopLevelStatusAccepted           = "accepted"
	TopLevelStatusBuildFailed        = "build_failed"
	TopLevelStatusWrongOutput        = "wrong_output"
	TopLevelStatusWhitespaceMismatch = "output_whitespace_mismatch"
	TopLevelStatusTimeExceeded       = "time_exceeded"
	TopLevelStatusMemoryExceeded     = "memory_exceeded"
	TopLevelStatusRuntimeError       = "runtime_error"
	TopLevelStatusInternalError      = "internal_error"
)

func buildStatusFromCommand(result commandResult) string {
	if result.exitCode != 0 || result.timedOut {
		return BuildStatusFailed
	}

	return BuildStatusOK
}

func testStatusFromCommand(result commandResult, expectedStdout string) string {
	switch {
	case result.timedOut:
		return TestStatusTimeExceeded
	case result.exitCode != 0:
		return TestStatusRuntimeError
	case result.stdoutTruncated || result.stdout != expectedStdout:
		return TestStatusWrongOutput
	default:
		return TestStatusAccepted
	}
}

func topLevelStatus(build BuildResult, tests []TestResult) string {
	switch build.Status {
	case BuildStatusOK:
	case BuildStatusFailed:
		return TopLevelStatusBuildFailed
	case BuildStatusInternalError:
		return TopLevelStatusInternalError
	default:
		return TopLevelStatusInternalError
	}

	for _, test := range tests {
		switch test.Status {
		case TestStatusAccepted:
			continue
		case TestStatusWrongOutput:
			return TopLevelStatusWrongOutput
		case TestStatusWhitespaceMismatch:
			return TopLevelStatusWhitespaceMismatch
		case TestStatusTimeExceeded:
			return TopLevelStatusTimeExceeded
		case TestStatusMemoryExceeded:
			return TopLevelStatusMemoryExceeded
		case TestStatusRuntimeError:
			return TopLevelStatusRuntimeError
		case TestStatusInternalError:
			return TopLevelStatusInternalError
		default:
			return TopLevelStatusInternalError
		}
	}

	return TopLevelStatusAccepted
}
