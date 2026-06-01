package api

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"goboxd/internal/language"
	"goboxd/internal/runner"
	"goboxd/internal/validate"
)

type healthResponse struct {
	Status string `json:"status"`
}

type decodedRunRequest struct {
	req        RunRequest
	definition language.Definition
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

func (s *Server) handleRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeAPIError(w, http.StatusMethodNotAllowed, ErrorMethodNotAllowed, "POST is required for /run")
		return
	}

	decoded, ok := s.decodeRunRequest(w, r)
	if !ok {
		return
	}

	result, err := s.runner.Run(r.Context(), newRunnerRequest(decoded.req, decoded.definition))
	if err != nil {
		s.writeRunError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newRunResponse(result))
}

func (s *Server) decodeRunRequest(w http.ResponseWriter, r *http.Request) (decodedRunRequest, bool) {
	var req RunRequest

	r.Body = http.MaxBytesReader(w, r.Body, s.maxRunRequestBytes())
	decoder := newJSONDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		if isRequestTooLarge(err) {
			writeAPIError(w, http.StatusRequestEntityTooLarge, ErrorRequestTooLarge, "request body is too large")
			return decodedRunRequest{}, false
		}

		writeAPIError(w, http.StatusBadRequest, ErrorBadJSON, "request body must be valid JSON")
		return decodedRunRequest{}, false
	}

	var extra struct{}
	if err := decoder.Decode(&extra); err != io.EOF {
		if isRequestTooLarge(err) {
			writeAPIError(w, http.StatusRequestEntityTooLarge, ErrorRequestTooLarge, "request body is too large")
			return decodedRunRequest{}, false
		}

		writeAPIError(w, http.StatusBadRequest, ErrorBadJSON, "request body must contain a single JSON object")
		return decodedRunRequest{}, false
	}

	definition, code, message, ok := s.runRequestValidationError(req)
	if ok {
		writeAPIError(w, http.StatusBadRequest, code, message)
		return decodedRunRequest{}, false
	}

	return decodedRunRequest{
		req:        applyLanguageDefaults(req, definition),
		definition: definition,
	}, true
}

func (s *Server) runRequestValidationError(req RunRequest) (language.Definition, string, string, bool) {
	if strings.TrimSpace(req.Language) == "" {
		return language.Definition{}, ErrorLanguageRequired, "language is required", true
	}

	definition, ok := s.languages.Lookup(req.Language)
	if !ok {
		return language.Definition{}, ErrorUnknownLanguage, "language is not registered", true
	}

	if req.Source == "" {
		return language.Definition{}, ErrorSourceRequired, "source is required", true
	}

	if int64(len(req.Source)) > s.cfg.MaxSourceBytes {
		return language.Definition{}, ErrorSourceTooLarge, "source exceeds the maximum size", true
	}

	if len(req.Tests) == 0 {
		return language.Definition{}, ErrorTestsRequired, "at least one test is required", true
	}

	if len(req.Tests) > s.cfg.MaxTests {
		return language.Definition{}, ErrorTooManyTests, "too many tests were submitted", true
	}

	if req.SourceFilename != "" {
		if err := validate.Filename(req.SourceFilename); err != nil {
			return language.Definition{}, ErrorInvalidFilename, "source_filename is invalid", true
		}
	}

	if req.ArtifactFilename != "" {
		if err := validate.Filename(req.ArtifactFilename); err != nil {
			return language.Definition{}, ErrorInvalidFilename, "artifact_filename is invalid", true
		}
	}

	for _, test := range req.Tests {
		if test.ExpectedStdout == nil {
			return language.Definition{}, ErrorExpectedStdoutRequired, "tests expected_stdout is required", true
		}

		if int64(len(test.Stdin)) > s.cfg.MaxStdinBytes {
			return language.Definition{}, ErrorStdinTooLarge, "test stdin exceeds the maximum size", true
		}

		if int64(len(*test.ExpectedStdout)) > s.cfg.MaxExpectedStdoutBytes {
			return language.Definition{}, ErrorExpectedStdoutTooLarge, "test expected_stdout exceeds the maximum size", true
		}
	}

	if req.Build != nil {
		if code, message, ok := validateStepOptions(definition, "build", req.Build); ok {
			return language.Definition{}, code, message, true
		}
	}

	if req.Run != nil {
		if code, message, ok := validateStepOptions(definition, "run", req.Run); ok {
			return language.Definition{}, code, message, true
		}
	}

	return definition, "", "", false
}

func validateStepOptions(definition language.Definition, step string, options *StepOptions) (string, string, bool) {
	if options == nil {
		return "", "", false
	}

	if len(options.Flags) > 0 {
		switch step {
		case "build":
			if len(definition.BuildFlagAllowList) == 0 {
				return ErrorDisallowedFlag, "build flags are not allowed for this language", true
			}

			if err := validate.Flags(options.Flags, definition.BuildFlagAllowList); err != nil {
				return ErrorDisallowedFlag, err.Error(), true
			}
		case "run":
			if len(definition.RunFlagAllowList) == 0 {
				return ErrorDisallowedFlag, "run flags are not allowed in Stage 1", true
			}

			if err := validate.Flags(options.Flags, definition.RunFlagAllowList); err != nil {
				return ErrorDisallowedFlag, err.Error(), true
			}
		}
	}

	if options.Limits != nil {
		if err := validate.LimitOverrides(
			options.Limits.WallTimeMS,
			options.Limits.MemoryKB,
			options.Limits.MaxProcesses,
		); err != nil {
			return ErrorLimitOutOfRange, err.Error(), true
		}
	}

	return "", "", false
}

func applyLanguageDefaults(req RunRequest, definition language.Definition) RunRequest {
	if req.SourceFilename == "" {
		req.SourceFilename = definition.DefaultSourceFilename
	}

	if req.ArtifactFilename == "" {
		req.ArtifactFilename = definition.DefaultArtifactFilename
	}

	return req
}

func isRequestTooLarge(err error) bool {
	var maxBytesErr *http.MaxBytesError
	return errors.As(err, &maxBytesErr)
}

func (s *Server) writeRunError(w http.ResponseWriter, err error) {
	s.logger.Printf("runner error: %v", err)

	if runner.IsWorkspaceError(err) {
		writeAPIError(w, http.StatusInternalServerError, ErrorWorkspace, "workspace error")
		return
	}

	if runner.IsSandboxError(err) {
		writeAPIError(w, http.StatusInternalServerError, ErrorSandbox, "sandbox error")
		return
	}

	writeAPIError(w, http.StatusInternalServerError, ErrorInternal, "runner error")
}

func newRunnerRequest(req RunRequest, definition language.Definition) runner.Request {
	return runner.Request{
		Language:         definition,
		Source:           req.Source,
		SourceFilename:   req.SourceFilename,
		ArtifactFilename: req.ArtifactFilename,
		Build: runner.Step{
			Flags:  stepFlags(req.Build),
			Limits: applyLimitOverrides(definition.DefaultBuildLimits, req.Build),
		},
		Run: runner.Step{
			Flags:  stepFlags(req.Run),
			Limits: applyLimitOverrides(definition.DefaultRunLimits, req.Run),
		},
		Tests: newRunnerTests(req.Tests),
	}
}

func stepFlags(options *StepOptions) []string {
	if options == nil || len(options.Flags) == 0 {
		return nil
	}

	flags := make([]string, len(options.Flags))
	copy(flags, options.Flags)
	return flags
}

func applyLimitOverrides(defaults language.Limits, options *StepOptions) language.Limits {
	if options == nil || options.Limits == nil {
		return defaults
	}

	limits := defaults
	if options.Limits.WallTimeMS != nil {
		limits.WallTimeMS = *options.Limits.WallTimeMS
	}
	if options.Limits.MemoryKB != nil {
		limits.MemoryKB = *options.Limits.MemoryKB
	}
	if options.Limits.MaxProcesses != nil {
		limits.MaxProcesses = *options.Limits.MaxProcesses
	}

	return limits
}

func newRunnerTests(tests []RunTestRequest) []runner.Test {
	runnerTests := make([]runner.Test, 0, len(tests))
	for _, test := range tests {
		expectedStdout := ""
		if test.ExpectedStdout != nil {
			expectedStdout = *test.ExpectedStdout
		}

		runnerTests = append(runnerTests, runner.Test{
			Stdin:          test.Stdin,
			ExpectedStdout: expectedStdout,
		})
	}

	return runnerTests
}

func newRunResponse(result runner.Result) RunResponse {
	response := RunResponse{
		Status: result.Status,
		Build: BuildResult{
			Status:     result.Build.Status,
			Stdout:     result.Build.Stdout,
			Stderr:     result.Build.Stderr,
			DurationMS: result.Build.DurationMS,
		},
		Tests: make([]TestResult, 0, len(result.Tests)),
	}

	for _, test := range result.Tests {
		response.Tests = append(response.Tests, TestResult{
			Status:       test.Status,
			Stdout:       test.Stdout,
			Stderr:       test.Stderr,
			DurationMS:   test.DurationMS,
			MemoryPeakKB: test.MemoryPeakKB,
		})
	}

	return response
}
