// Package api provides the HTTP handlers for the goboxd service.
package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/thesouldev/goboxd/internal/language"
	"github.com/thesouldev/goboxd/internal/models"
	"github.com/thesouldev/goboxd/internal/runner"
	"github.com/thesouldev/goboxd/internal/validation"
)

// Handler holds the dependencies for HTTP request handling.
type Handler struct {
	registry *language.Registry
	runner   *runner.Runner
}

// NewHandler creates a Handler with the given dependencies.
func NewHandler(registry *language.Registry, runner *runner.Runner) *Handler {
	return &Handler{
		registry: registry,
		runner:   runner,
	}
}

// Healthz handles GET /healthz. Returns 200 OK when the service is alive.
func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// Run handles POST /run. Validates the request, executes code in a sandbox,
// and returns per-test results.
func (h *Handler) Run(w http.ResponseWriter, r *http.Request) {
	// Decode request body.
	var req models.RunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON: "+err.Error())
		return
	}

	// Validate the request.
	if err := validation.ValidateRunRequest(&req, h.registry); err != nil {
		code := "bad_request"
		if strings.Contains(err.Error(), "filename") {
			code = "invalid_filename"
		} else if strings.Contains(err.Error(), "language") {
			code = "unknown_language"
		} else if strings.Contains(err.Error(), "size") {
			code = "oversize_body"
		} else if strings.Contains(err.Error(), "flag") {
			code = "disallowed_flag"
		}
		writeError(w, http.StatusBadRequest, code, err.Error())
		return
	}

	// Look up the language.
	lang, ok := h.registry.Get(req.Language)
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown_language", "unsupported language: "+req.Language)
		return
	}

	// If no tests provided, create a single test with empty stdin/expected.
	if len(req.Tests) == 0 {
		req.Tests = []models.TestCase{{}}
	}

	// Execute in sandbox.
	resp, err := h.runner.Run(r.Context(), &req, lang)
	if err != nil {
		log.Printf("ERROR: run failed: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "execution failed")
		return
	}

	// Return results.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

// writeError sends a JSON error response.
func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(models.ErrorResponse{
		Error: models.ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}
