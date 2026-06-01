package api

import (
	"encoding/json"
	"io"
)

// RunRequest is the JSON body accepted by POST /run.
type RunRequest struct {
	Language         string           `json:"language"`
	Source           string           `json:"source"`
	SourceFilename   string           `json:"source_filename,omitempty"`
	ArtifactFilename string           `json:"artifact_filename,omitempty"`
	Build            *StepOptions     `json:"build,omitempty"`
	Run              *StepOptions     `json:"run,omitempty"`
	Tests            []RunTestRequest `json:"tests"`
}

// StepOptions contains optional build or run overrides.
type StepOptions struct {
	Flags  []string        `json:"flags,omitempty"`
	Limits *LimitOverrides `json:"limits,omitempty"`
}

// LimitOverrides contains optional resource limit overrides.
type LimitOverrides struct {
	WallTimeMS   *int `json:"wall_time_ms,omitempty"`
	MemoryKB     *int `json:"memory_kb,omitempty"`
	MaxProcesses *int `json:"max_processes,omitempty"`
}

// RunTestRequest is one test case in a POST /run request.
type RunTestRequest struct {
	Stdin          string  `json:"stdin,omitempty"`
	ExpectedStdout *string `json:"expected_stdout"`
}

func newJSONDecoder(body io.Reader) *json.Decoder {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	return decoder
}
