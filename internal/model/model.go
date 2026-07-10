package model

type SourceFile struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

type TestCase struct {
	Stdin          string `json:"stdin"`
	ExpectedStdout string `json:"expected_stdout"`
}

type ExecuteRequest struct {
	Language      string       `json:"language"`
	Files         []SourceFile `json:"files"`
	Stdin         string       `json:"stdin,omitempty"`
	TimeoutMS     int          `json:"timeout_ms,omitempty"`
	MemoryLimitMB int          `json:"memory_limit_mb,omitempty"`
	TestCases     []TestCase   `json:"test_cases,omitempty"`
}

type TestResult struct {
	Passed          bool   `json:"passed"`
	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	ExitCode        int    `json:"exit_code"`
	DurationMS      int64  `json:"duration_ms"`
	OutputTruncated bool `json:"output_truncated"`
}

type ExecuteResponse struct {
	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	ExitCode        int    `json:"exit_code"`
	DurationMS      int64  `json:"duration_ms"`
	OutputTruncated bool `json:"output_truncated"`
	Tests []TestResult `json:"tests,omitempty"`
}
