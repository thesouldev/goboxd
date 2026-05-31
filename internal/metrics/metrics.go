package metrics

import "sync/atomic"

var TotalJobs int64
var CompletedJobs int64
var FailedJobs int64
var ActiveWorkers int64
var TotalExecutionTime int64

// Additional observability metrics
var TotalCompileTime int64
var TotalCompileJobs int64

var LanguageJobsPy3 int64
var LanguageJobsNode int64
var LanguageJobsCpp int64

var StatusAccepted int64
var StatusWrongOutput int64
var StatusRuntimeError int64
var StatusBuildFailed int64
var StatusTimeExceeded int64
var StatusInternalErr int64

func IncrementTotalJobs() {
	atomic.AddInt64(&TotalJobs, 1)
}

func IncrementCompletedJobs() {
	atomic.AddInt64(&CompletedJobs, 1)
}

func IncrementFailedJobs() {
	atomic.AddInt64(&FailedJobs, 1)
}

func IncrementActiveWorkers() {
	atomic.AddInt64(&ActiveWorkers, 1)
}

func DecrementActiveWorkers() {
	atomic.AddInt64(&ActiveWorkers, -1)
}

func AddExecutionTime(ms int64) {
	atomic.AddInt64(&TotalExecutionTime, ms)
}

func AddCompileTime(ms int64) {
	atomic.AddInt64(&TotalCompileTime, ms)
	atomic.AddInt64(&TotalCompileJobs, 1)
}

func IncrementLanguageJob(lang string) {
	switch lang {
	case "py3":
		atomic.AddInt64(&LanguageJobsPy3, 1)
	case "node":
		atomic.AddInt64(&LanguageJobsNode, 1)
	case "cpp":
		atomic.AddInt64(&LanguageJobsCpp, 1)
	}
}

func IncrementStatus(status string) {
	switch status {
	case "accepted":
		atomic.AddInt64(&StatusAccepted, 1)
	case "wrong_output":
		atomic.AddInt64(&StatusWrongOutput, 1)
	case "runtime_error":
		atomic.AddInt64(&StatusRuntimeError, 1)
	case "build_failed":
		atomic.AddInt64(&StatusBuildFailed, 1)
	case "time_exceeded":
		atomic.AddInt64(&StatusTimeExceeded, 1)
	case "internal_error":
		atomic.AddInt64(&StatusInternalErr, 1)
	}
}
