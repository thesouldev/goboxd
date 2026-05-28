package models

// RunRequest is the JSON body for POST /run.
type RunRequest struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

// RunResponse is the JSON body returned by POST /run.
type RunResponse struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exit_code"`
	Error    string `json:"error,omitempty"`
}
