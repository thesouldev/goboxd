package api

import (
	"encoding/json"
	"net/http"
)

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}

func RunHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := RunResponse{
		Status: "accepted",
		Build: BuildResponse{
			Status: "ok",
		},
		Tests: []TestResult{},
	}

	json.NewEncoder(w).Encode(response)
}
