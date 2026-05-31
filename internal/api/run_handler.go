package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/aditya-191005/goboxd/internal/metrics"
	"github.com/aditya-191005/goboxd/internal/models"
	"github.com/aditya-191005/goboxd/internal/validation"
	"github.com/google/uuid"
)

func RunHandler(ctx *AppContext) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var req models.RunRequest

		// Parse JSON request

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

			WriteError(
				w,
				http.StatusBadRequest,
				"invalid_json",
				"invalid json body",
			)

			return
		}

		// Validate request
		if err := validation.ValidateRunRequest(&req); err != nil {

			WriteError(
				w,
				http.StatusBadRequest,
				"validation_error",
				err.Error(),
			)

			return
		}

		// Validate language exists
		if _, exists := ctx.Registry[req.Language]; !exists {

			WriteError(
				w,
				http.StatusBadRequest,
				"unknown_language",
				"language not configured",
			)

			return
		}

		// CREATE JOB
		job := models.Job{
			ID:        uuid.NewString(),
			Request:   req,
			CreatedAt: time.Now(),
		}
		ctx.Store.Set(job.ID, models.JobResult{
			ID:     job.ID,
			Status: models.JobQueued,
		})
		// ENQUEUE JOB
		metrics.IncrementTotalJobs()
		ctx.Queue.Jobs <- job

		// RESPONSE
		WriteJSON(w, http.StatusOK, map[string]string{
			"status": "queued",
			"job_id": job.ID,
		})
	}
}
