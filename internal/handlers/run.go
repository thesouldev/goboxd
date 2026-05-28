package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/thesouldev/goboxd/internal/executor"
	"github.com/thesouldev/goboxd/internal/models"
)

// RunHandler handles POST /run requests. It decodes a RunRequest from the
// JSON body, executes the code, and returns a RunResponse.
func RunHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.RunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, models.RunResponse{
			ExitCode: 1,
			Error:    "invalid JSON: " + err.Error(),
		})
		return
	}

	if req.Language == "" {
		writeJSON(w, http.StatusBadRequest, models.RunResponse{
			ExitCode: 1,
			Error:    "language is required",
		})
		return
	}
	if req.Code == "" {
		writeJSON(w, http.StatusBadRequest, models.RunResponse{
			ExitCode: 1,
			Error:    "code is required",
		})
		return
	}

	if !executor.IsSupported(req.Language) {
		writeJSON(w, http.StatusBadRequest, models.RunResponse{
			ExitCode: 1,
			Error:    "unsupported language: " + req.Language,
		})
		return
	}

	resp := executor.Execute(r.Context(), req.Language, req.Code)
	writeJSON(w, http.StatusOK, resp)
}

// writeJSON marshals v as JSON and writes it to w with the given status code.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
