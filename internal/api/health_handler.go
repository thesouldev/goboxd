package api

import (
	"net/http"
	"os/exec"
	"runtime"

	"github.com/aditya-191005/goboxd/internal/metrics"
)

func HealthHandler() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		WriteJSON(w, http.StatusOK, map[string]any{
			"status": "ok",
		})
	}
}

func ReadyzHandler(ctx *AppContext) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		languages := map[string]any{}

		allHealthy := true

		// Docker check
		dockerErr := exec.Command(
			"docker",
			"ps",
		).Run()

		// nsjail check
		nsjailErr := exec.Command(
			"docker",
			"run",
			"--rm",
			"goboxd-sandbox",
			"nsjail",
			"--help",
		).Run()

		for key, lang := range ctx.Registry {

			languages[key] = map[string]any{
				"name":       lang.Name,
				"image":      lang.Image,
				"filename":   lang.Filename,
				"compiled":   len(lang.Compile) > 0,
				"configured": true,
			}
		}

		status := "ok"

		if dockerErr != nil || nsjailErr != nil {

			status = "degraded"
			allHealthy = false
		}

		response := map[string]any{
			"status": status,

			"checks": map[string]any{
				"docker": dockerErr == nil,
				"nsjail": nsjailErr == nil,
			},

			"languages": languages,
		}

		if !allHealthy {

			WriteJSON(
				w,
				http.StatusServiceUnavailable,
				response,
			)

			return
		}

		WriteJSON(
			w,
			http.StatusOK,
			response,
		)
	}
}

func InfoHandler(ctx *AppContext) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		registeredLanguages := []map[string]any{}

		for key, lang := range ctx.Registry {

			registeredLanguages = append(
				registeredLanguages,
				map[string]any{
					"id":       key,
					"name":     lang.Name,
					"filename": lang.Filename,
					"compiled": len(lang.Compile) > 0,
				},
			)
		}

		avgExecution := int64(0)

		if metrics.CompletedJobs > 0 {

			avgExecution =
				metrics.TotalExecutionTime /
					metrics.CompletedJobs
		}

		WriteJSON(w, http.StatusOK, map[string]any{

			"service": "goboxd",

			"runtime": map[string]any{
				"go_version": runtime.Version(),
				"os":         runtime.GOOS,
				"arch":       runtime.GOARCH,
			},

			"languages": registeredLanguages,

			"limits": map[string]any{
				"memory":       "128m",
				"cpus":         "1",
				"pids_limit":   64,
				"output_limit": "1mb",
			},

			"stats": map[string]any{
				"jobs_total":      metrics.TotalJobs,
				"jobs_completed":  metrics.CompletedJobs,
				"jobs_failed":     metrics.FailedJobs,
				"active_workers":  metrics.ActiveWorkers,
				"avg_executionms": avgExecution,
			},
		})
	}
}
