package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/thesouldev/goboxd/internal/executor"
	"github.com/thesouldev/goboxd/internal/models"
)

// RunHandler accepts POST /run, executes code, and returns the result as JSON.
func RunHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.RunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, models.RunResponse{
			ExitCode: 1, Error: "invalid JSON: " + err.Error(),
		})
		return
	}

	if req.Language == "" {
		writeJSON(w, http.StatusBadRequest, models.RunResponse{
			ExitCode: 1, Error: "language is required",
		})
		return
	}
	if req.Code == "" {
		writeJSON(w, http.StatusBadRequest, models.RunResponse{
			ExitCode: 1, Error: "code is required",
		})
		return
	}
	if !executor.IsSupported(req.Language) {
		writeJSON(w, http.StatusBadRequest, models.RunResponse{
			ExitCode: 1, Error: "unsupported language: " + req.Language,
		})
		return
	}

	resp := executor.Execute(r.Context(), req.Language, req.Code)
	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
