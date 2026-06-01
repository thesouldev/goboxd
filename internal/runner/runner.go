package runner

import (
	"github.com/BriefJarl/goboxd-sandbox/internal/sandbox"
)

type TestCase struct {
	Stdin          string
	ExpectedStdout string
}

type TestResult struct {
	Status string `json:"status"`
}

func ExecuteTests(language string, ws *sandbox.Workspace, tests []TestCase) []TestResult {
	var results []TestResult

	for _, test := range tests {
		var execResult sandbox.ExecutionResult

		if language == "py3" {
			execResult = sandbox.ExecutePython(ws, test.Stdin)
		} else if language == "cpp" {
			execResult = sandbox.ExecuteCPP(ws, test.Stdin)
		}

		status := CompareOutput(
			execResult,
			test.ExpectedStdout,
		)

		results = append(results, TestResult{
			Status: status,
		})
	}

	return results
}
