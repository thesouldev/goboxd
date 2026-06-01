package runner

import (
	"strings"

	"github.com/BriefJarl/goboxd-sandbox/internal/sandbox"
)

func CompareOutput(result sandbox.ExecutionResult, expected string) string {
	if result.TimedOut {
		return "time_exceeded"
	}

	if result.Err != nil {
		if strings.TrimSpace(result.Stderr) != "" {
			if strings.Contains(result.Stderr, "error") ||
				strings.Contains(result.Stderr, "Traceback") {
				return "runtime_error"
			}
		}

		return "runtime_error"
	}

	actual := strings.TrimSpace(result.Stdout)
	expected = strings.TrimSpace(expected)

	if actual == expected {
		return "accepted"
	}

	return "wrong_output"
}
