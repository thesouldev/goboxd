package api

import (
	"fmt"
	"net/http"
	"sync/atomic"

	"github.com/aditya-191005/goboxd/internal/metrics"
)

func MetricsHandler(ctx *AppContext) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		if r.Header.Get("Accept") == "application/json" {
			avgExecution := int64(0)
			completed := atomic.LoadInt64(&metrics.CompletedJobs)
			if completed > 0 {
				avgExecution = atomic.LoadInt64(&metrics.TotalExecutionTime) / completed
			}

			avgCompile := int64(0)
			compileJobs := atomic.LoadInt64(&metrics.TotalCompileJobs)
			if compileJobs > 0 {
				avgCompile = atomic.LoadInt64(&metrics.TotalCompileTime) / compileJobs
			}

			WriteJSON(w, http.StatusOK, map[string]any{
				"jobs_total":            atomic.LoadInt64(&metrics.TotalJobs),
				"jobs_completed":        atomic.LoadInt64(&metrics.CompletedJobs),
				"jobs_failed":           atomic.LoadInt64(&metrics.FailedJobs),
				"active_workers":        atomic.LoadInt64(&metrics.ActiveWorkers),
				"queue_size":            len(ctx.Queue.Jobs),
				"avg_execution_ms":      avgExecution,
				"avg_compile_ms":        avgCompile,
				"language_jobs_py3":     atomic.LoadInt64(&metrics.LanguageJobsPy3),
				"language_jobs_node":    atomic.LoadInt64(&metrics.LanguageJobsNode),
				"language_jobs_cpp":     atomic.LoadInt64(&metrics.LanguageJobsCpp),
				"status_accepted":       atomic.LoadInt64(&metrics.StatusAccepted),
				"status_wrong_output":   atomic.LoadInt64(&metrics.StatusWrongOutput),
				"status_runtime_error":  atomic.LoadInt64(&metrics.StatusRuntimeError),
				"status_build_failed":   atomic.LoadInt64(&metrics.StatusBuildFailed),
				"status_time_exceeded":  atomic.LoadInt64(&metrics.StatusTimeExceeded),
				"status_internal_error": atomic.LoadInt64(&metrics.StatusInternalErr),
			})
			return
		}

		// Prometheus standard text format
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		w.WriteHeader(http.StatusOK)

		fmt.Fprintf(w, "# HELP goboxd_jobs_total Total number of jobs processed.\n")
		fmt.Fprintf(w, "# TYPE goboxd_jobs_total counter\n")
		fmt.Fprintf(w, "goboxd_jobs_total %d\n\n", atomic.LoadInt64(&metrics.TotalJobs))

		fmt.Fprintf(w, "# HELP goboxd_jobs_completed Total number of successfully completed jobs.\n")
		fmt.Fprintf(w, "# TYPE goboxd_jobs_completed counter\n")
		fmt.Fprintf(w, "goboxd_jobs_completed %d\n\n", atomic.LoadInt64(&metrics.CompletedJobs))

		fmt.Fprintf(w, "# HELP goboxd_jobs_failed Total number of failed jobs.\n")
		fmt.Fprintf(w, "# TYPE goboxd_jobs_failed counter\n")
		fmt.Fprintf(w, "goboxd_jobs_failed %d\n\n", atomic.LoadInt64(&metrics.FailedJobs))

		fmt.Fprintf(w, "# HELP goboxd_active_workers Number of active worker goroutines.\n")
		fmt.Fprintf(w, "# TYPE goboxd_active_workers gauge\n")
		fmt.Fprintf(w, "goboxd_active_workers %d\n\n", atomic.LoadInt64(&metrics.ActiveWorkers))

		fmt.Fprintf(w, "# HELP goboxd_queue_depth Current size of the job queue.\n")
		fmt.Fprintf(w, "# TYPE goboxd_queue_depth gauge\n")
		fmt.Fprintf(w, "goboxd_queue_depth %d\n\n", len(ctx.Queue.Jobs))

		fmt.Fprintf(w, "# HELP goboxd_execution_duration_ms_sum Total execution duration in milliseconds.\n")
		fmt.Fprintf(w, "# TYPE goboxd_execution_duration_ms_sum counter\n")
		fmt.Fprintf(w, "goboxd_execution_duration_ms_sum %d\n\n", atomic.LoadInt64(&metrics.TotalExecutionTime))

		fmt.Fprintf(w, "# HELP goboxd_compile_duration_ms_sum Total compile duration in milliseconds.\n")
		fmt.Fprintf(w, "# TYPE goboxd_compile_duration_ms_sum counter\n")
		fmt.Fprintf(w, "goboxd_compile_duration_ms_sum %d\n\n", atomic.LoadInt64(&metrics.TotalCompileTime))

		// Runtime breakdowns
		fmt.Fprintf(w, "# HELP goboxd_jobs_by_language_total Total jobs by language.\n")
		fmt.Fprintf(w, "# TYPE goboxd_jobs_by_language_total counter\n")
		fmt.Fprintf(w, "goboxd_jobs_by_language_total{language=\"py3\"} %d\n", atomic.LoadInt64(&metrics.LanguageJobsPy3))
		fmt.Fprintf(w, "goboxd_jobs_by_language_total{language=\"node\"} %d\n", atomic.LoadInt64(&metrics.LanguageJobsNode))
		fmt.Fprintf(w, "goboxd_jobs_by_language_total{language=\"cpp\"} %d\n\n", atomic.LoadInt64(&metrics.LanguageJobsCpp))

		// Failure classifications
		fmt.Fprintf(w, "# HELP goboxd_jobs_by_status_total Total jobs by status.\n")
		fmt.Fprintf(w, "# TYPE goboxd_jobs_by_status_total counter\n")
		fmt.Fprintf(w, "goboxd_jobs_by_status_total{status=\"accepted\"} %d\n", atomic.LoadInt64(&metrics.StatusAccepted))
		fmt.Fprintf(w, "goboxd_jobs_by_status_total{status=\"wrong_output\"} %d\n", atomic.LoadInt64(&metrics.StatusWrongOutput))
		fmt.Fprintf(w, "goboxd_jobs_by_status_total{status=\"runtime_error\"} %d\n", atomic.LoadInt64(&metrics.StatusRuntimeError))
		fmt.Fprintf(w, "goboxd_jobs_by_status_total{status=\"build_failed\"} %d\n", atomic.LoadInt64(&metrics.StatusBuildFailed))
		fmt.Fprintf(w, "goboxd_jobs_by_status_total{status=\"time_exceeded\"} %d\n", atomic.LoadInt64(&metrics.StatusTimeExceeded))
		fmt.Fprintf(w, "goboxd_jobs_by_status_total{status=\"internal_error\"} %d\n", atomic.LoadInt64(&metrics.StatusInternalErr))
	}
}
