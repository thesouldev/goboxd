package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func JobHandler(ctx *AppContext) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		jobID := chi.URLParam(r, "id")

		result, ok := ctx.Store.Get(jobID)
		if !ok {

			WriteError(
				w,
				http.StatusNotFound,
				"job_not_found",
				"job does not exist",
			)

			return
		}

		WriteJSON(w, http.StatusOK, result)
	}
}
