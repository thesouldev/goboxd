package api

import (
	"encoding/json"
	"net/http"
)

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

// RunResponse is the successful JSON shape returned by POST /run.
type RunResponse struct {
	Status string       `json:"status"`
	Build  BuildResult  `json:"build"`
	Tests  []TestResult `json:"tests"`
}

// BuildResult describes the build step.
type BuildResult struct {
	Status     string `json:"status"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	DurationMS int64  `json:"duration_ms"`
}

// TestResult describes one submitted test case.
type TestResult struct {
	Status       string `json:"status"`
	Stdout       string `json:"stdout"`
	Stderr       string `json:"stderr"`
	DurationMS   int64  `json:"duration_ms"`
	MemoryPeakKB int64  `json:"memory_peak_kb"`
}

func writeJSON(w http.ResponseWriter, statusCode int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(value)
}
