package models

// RunRequest is the JSON body accepted by POST /run.
type RunRequest struct {
	Language string `json:"language"` // e.g. "python", "bash", "node", "c", "cpp", "java"
	Code     string `json:"code"`     // source code to execute
}

// RunResponse is the JSON body returned by POST /run.
type RunResponse struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exit_code"`
	Error    string `json:"error,omitempty"` // set only on service-level errors
}
