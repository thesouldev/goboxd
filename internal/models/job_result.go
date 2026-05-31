package models

type JobStatus string

const (
	JobQueued        JobStatus = "queued"
	JobRunning       JobStatus = "running"
	JobCompleted     JobStatus = "completed"
	JobFailed        JobStatus = "failed"
	JobAccepted      JobStatus = "accepted"
	JobWrongOutput   JobStatus = "wrong_output"
	JobRuntimeError  JobStatus = "runtime_error"
	JobBuildFailed   JobStatus = "build_failed"
	JobTimeExceeded  JobStatus = "time_exceeded"
	JobInternalError JobStatus = "internal_error"
)

type TestCaseResult struct {
	TestIndex int       `json:"test_index"`
	Passed    bool      `json:"passed"`
	Status    JobStatus `json:"status"`
	Expected  string    `json:"expected"`
	Actual    string    `json:"actual"`
	Stderr    string    `json:"stderr"`
	Error     string    `json:"error"`
	ExitCode  int       `json:"exit_code"`
	TimeMS    int64     `json:"time_ms"`
}

type JobResult struct {
	ID        string           `json:"id"`
	Status    JobStatus        `json:"status"`
	Passed    bool             `json:"passed"`
	Stdout    string           `json:"stdout"`
	Stderr    string           `json:"stderr"`
	ExitCode  int              `json:"exit_code"`
	Error     string           `json:"error"`
	Result    ExecutionResult  `json:"result"`
	TestCases []TestCaseResult `json:"test_cases"`
}
