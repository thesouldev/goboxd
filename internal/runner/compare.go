package runner

import "strings"

const (
	StatusAccepted     = "accepted"
	StatusWrongOutput  = "wrong_output"
	StatusRuntimeError = "runtime_error"
	StatusTimeExceeded = "time_exceeded"
	StatusBuildFailed  = "build_failed"
)

func CompareOutput(actual string, expected string) string {
	actual = strings.TrimSpace(actual)
	expected = strings.TrimSpace(expected)

	if actual == expected {
		return StatusAccepted
	}

	return StatusWrongOutput
}
