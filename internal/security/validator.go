package security

import (
	"fmt"
	"strings"

	"github.com/BriefJarl/goboxd-sandbox/internal/config"
)

const (
	MaxSourceSize   = 256 * 1024
	MaxStdinSize    = 64 * 1024
	MaxExpectedSize = 64 * 1024
)

type TestCase struct {
	Stdin          string
	ExpectedStdout string
}

type RunRequest struct {
	Language string
	Source   string
	Tests    []TestCase
}

func ValidateRunRequest(req *RunRequest, registry *config.Registry) error {
	if req == nil {
		return fmt.Errorf("request is required")
	}

	if strings.TrimSpace(req.Language) == "" {
		return fmt.Errorf("language is required")
	}

	_, err := registry.Get(req.Language)
	if err != nil {
		return fmt.Errorf("unsupported language")
	}

	if strings.TrimSpace(req.Source) == "" {
		return fmt.Errorf("source code is required")
	}

	if len(req.Source) > MaxSourceSize {
		return fmt.Errorf("source exceeds size limit")
	}

	if len(req.Tests) == 0 {
		return fmt.Errorf("at least one test case required")
	}

	for _, test := range req.Tests {
		if len(test.Stdin) > MaxStdinSize {
			return fmt.Errorf("stdin exceeds size limit")
		}

		if len(test.ExpectedStdout) > MaxExpectedSize {
			return fmt.Errorf("expected output exceeds size limit")
		}
	}

	return nil
}
