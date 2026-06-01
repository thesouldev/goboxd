package api

import (
	"strings"
	"testing"

	"goboxd/internal/config"
)

func TestRunRequestValidationAcceptsValidRequest(t *testing.T) {
	server := NewServer(config.Default(), nil)
	req := validRunRequest()

	if _, code, message, ok := server.runRequestValidationError(req); ok {
		t.Fatalf("runRequestValidationError returned %s %q", code, message)
	}
}

func TestRunRequestValidationRejectsInvalidRequests(t *testing.T) {
	cfg := config.Default()
	cfg.MaxSourceBytes = 8
	cfg.MaxTests = 2
	cfg.MaxStdinBytes = 4
	cfg.MaxExpectedStdoutBytes = 4

	tests := []struct {
		name string
		req  RunRequest
		code string
	}{
		{
			name: "missing language",
			req:  withLanguage(validRunRequest(), ""),
			code: ErrorLanguageRequired,
		},
		{
			name: "unknown language",
			req:  withLanguage(validRunRequest(), "ruby"),
			code: ErrorUnknownLanguage,
		},
		{
			name: "missing source",
			req:  withSource(validRunRequest(), ""),
			code: ErrorSourceRequired,
		},
		{
			name: "source too large",
			req:  withSource(validRunRequest(), strings.Repeat("a", int(cfg.MaxSourceBytes)+1)),
			code: ErrorSourceTooLarge,
		},
		{
			name: "missing tests",
			req:  withTests(validRunRequest(), nil),
			code: ErrorTestsRequired,
		},
		{
			name: "too many tests",
			req: withTests(validRunRequest(), []RunTestRequest{
				validTest(),
				validTest(),
				validTest(),
			}),
			code: ErrorTooManyTests,
		},
		{
			name: "missing expected stdout",
			req:  withTests(validRunRequest(), []RunTestRequest{{}}),
			code: ErrorExpectedStdoutRequired,
		},
		{
			name: "stdin too large",
			req: withTests(validRunRequest(), []RunTestRequest{{
				Stdin:          strings.Repeat("a", int(cfg.MaxStdinBytes)+1),
				ExpectedStdout: stringPtr("ok"),
			}}),
			code: ErrorStdinTooLarge,
		},
		{
			name: "expected stdout too large",
			req: withTests(validRunRequest(), []RunTestRequest{{
				ExpectedStdout: stringPtr(strings.Repeat("a", int(cfg.MaxExpectedStdoutBytes)+1)),
			}}),
			code: ErrorExpectedStdoutTooLarge,
		},
		{
			name: "invalid source filename",
			req:  withSourceFilename(validRunRequest(), "../main.py"),
			code: ErrorInvalidFilename,
		},
		{
			name: "invalid artifact filename",
			req:  withArtifactFilename(validRunRequest(), ".out"),
			code: ErrorInvalidFilename,
		},
		{
			name: "disallowed cpp build flag",
			req:  withBuildFlags(withLanguage(validRunRequest(), "cpp"), []string{"-O2", "-pipe"}),
			code: ErrorDisallowedFlag,
		},
		{
			name: "build flags for non cpp",
			req:  withBuildFlags(validRunRequest(), []string{"-O2"}),
			code: ErrorDisallowedFlag,
		},
		{
			name: "run flags",
			req:  withRunFlags(validRunRequest(), []string{"--debug"}),
			code: ErrorDisallowedFlag,
		},
		{
			name: "limit out of range",
			req:  withRunLimits(validRunRequest(), &LimitOverrides{WallTimeMS: intPtr(0)}),
			code: ErrorLimitOutOfRange,
		},
	}

	server := NewServer(cfg, nil)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, code, _, ok := server.runRequestValidationError(tt.req)
			if !ok {
				t.Fatal("runRequestValidationError accepted invalid request")
			}
			if code != tt.code {
				t.Fatalf("code = %q, want %q", code, tt.code)
			}
		})
	}
}

func TestApplyLanguageDefaults(t *testing.T) {
	server := NewServer(config.Default(), nil)

	py3Definition, ok := server.languages.Lookup("py3")
	if !ok {
		t.Fatal("py3 language was not registered")
	}

	py3Request := applyLanguageDefaults(validRunRequest(), py3Definition)
	if py3Request.SourceFilename != "main.py" {
		t.Fatalf("py3 source filename = %q, want main.py", py3Request.SourceFilename)
	}
	if py3Request.ArtifactFilename != "" {
		t.Fatalf("py3 artifact filename = %q, want empty", py3Request.ArtifactFilename)
	}

	cppDefinition, ok := server.languages.Lookup("cpp")
	if !ok {
		t.Fatal("cpp language was not registered")
	}

	cppRequest := applyLanguageDefaults(withLanguage(validRunRequest(), "cpp"), cppDefinition)
	if cppRequest.SourceFilename != "main.cpp" {
		t.Fatalf("cpp source filename = %q, want main.cpp", cppRequest.SourceFilename)
	}
	if cppRequest.ArtifactFilename != "main" {
		t.Fatalf("cpp artifact filename = %q, want main", cppRequest.ArtifactFilename)
	}
}

func validRunRequest() RunRequest {
	return RunRequest{
		Language: "py3",
		Source:   "print(1)",
		Tests:    []RunTestRequest{validTest()},
	}
}

func validTest() RunTestRequest {
	return RunTestRequest{ExpectedStdout: stringPtr("1\n")}
}

func withLanguage(req RunRequest, language string) RunRequest {
	req.Language = language
	return req
}

func withSource(req RunRequest, source string) RunRequest {
	req.Source = source
	return req
}

func withTests(req RunRequest, tests []RunTestRequest) RunRequest {
	req.Tests = tests
	return req
}

func withSourceFilename(req RunRequest, filename string) RunRequest {
	req.SourceFilename = filename
	return req
}

func withArtifactFilename(req RunRequest, filename string) RunRequest {
	req.ArtifactFilename = filename
	return req
}

func withBuildFlags(req RunRequest, flags []string) RunRequest {
	req.Build = &StepOptions{Flags: flags}
	return req
}

func withRunFlags(req RunRequest, flags []string) RunRequest {
	req.Run = &StepOptions{Flags: flags}
	return req
}

func withRunLimits(req RunRequest, limits *LimitOverrides) RunRequest {
	req.Run = &StepOptions{Limits: limits}
	return req
}

func stringPtr(value string) *string {
	return &value
}

func intPtr(value int) *int {
	return &value
}
