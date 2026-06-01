// Package models defines the shared data types used across the goboxd service.
// These are separated from handler and runner logic to avoid import cycles.
package models

// RunRequest is the JSON body for POST /run.
type RunRequest struct {
	Language         string     `json:"language"`
	Source           string     `json:"source"`
	SourceFilename   string     `json:"source_filename,omitempty"`
	ArtifactFilename string     `json:"artifact_filename,omitempty"`
	Build            *StepOpts  `json:"build,omitempty"`
	Run              *StepOpts  `json:"run,omitempty"`
	Tests            []TestCase `json:"tests"`
}

// StepOpts holds per-step (build or run) configuration overrides.
type StepOpts struct {
	Limits *LimitsOpts `json:"limits,omitempty"`
	Flags  []string    `json:"flags,omitempty"`
}

// LimitsOpts are optional per-request resource limit overrides.
type LimitsOpts struct {
	WallTimeS    *int `json:"wall_time_s,omitempty"`
	MemoryKB     *int `json:"memory_kb,omitempty"`
	MaxProcesses *int `json:"max_processes,omitempty"`
}

// TestCase is a single test with optional stdin and expected stdout.
type TestCase struct {
	Stdin          string `json:"stdin"`
	ExpectedStdout string `json:"expected_stdout"`
}

// RunResponse is the JSON body returned by POST /run.
type RunResponse struct {
	Status string       `json:"status"`
	Build  *StepResult  `json:"build,omitempty"`
	Tests  []TestResult `json:"tests,omitempty"`
}

// StepResult holds the outcome of a build or run step.
type StepResult struct {
	Status     string `json:"status"` // "ok", "failed", "internal_error"
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	DurationMs int64  `json:"duration_ms"`
}

// TestResult holds the outcome of a single test case execution.
type TestResult struct {
	Status       string `json:"status"` // "accepted", "wrong_output", etc.
	Stdout       string `json:"stdout"`
	Stderr       string `json:"stderr"`
	DurationMs   int64  `json:"duration_ms"`
	MemoryPeakKb *int   `json:"memory_peak_kb,omitempty"`
}

// ErrorResponse represents a 400 bad request error.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail holds error details.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
