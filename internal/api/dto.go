package api

type RunRequest struct {
	Language string     `json:"language"`
	Source   string     `json:"source"`
	Tests    []TestCase `json:"tests"`
}

type TestCase struct {
	Stdin          string `json:"stdin"`
	ExpectedStdout string `json:"expected_stdout"`
}

type RunResponse struct {
	Status string        `json:"status"`
	Build  BuildResponse `json:"build"`
	Tests  []TestResult  `json:"tests"`
}

type BuildResponse struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

type TestResult struct {
	Status string `json:"status"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr,omitempty"`
}
