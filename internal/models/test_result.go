package models

type TestResult struct {
	Passed         bool
	ExpectedOutput string
	ActualOutput   string
	Error          string
}
