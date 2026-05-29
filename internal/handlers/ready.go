package handlers

import (
	"net/http"

	"github.com/thesouldev/goboxd/internal/executor"
)

// readyResponse is the JSON body returned by GET /readyz.
type readyResponse struct {
	Ready    bool                     `json:"ready"`
	Runtimes []executor.RuntimeStatus `json:"runtimes"`
}

// ReadyHandler is a readiness probe — checks that all language runtimes are available.
// Returns 200 if all runtimes are found, 503 if any are missing.
func ReadyHandler(w http.ResponseWriter, r *http.Request) {
	statuses := executor.CheckRuntimes()

	allReady := true
	for _, s := range statuses {
		if !s.Ready {
			allReady = false
			break
		}
	}

	resp := readyResponse{
		Ready:    allReady,
		Runtimes: statuses,
	}

	status := http.StatusOK
	if !allReady {
		status = http.StatusServiceUnavailable
	}

	writeJSON(w, status, resp)
}
