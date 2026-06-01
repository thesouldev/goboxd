package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/BriefJarl/goboxd-sandbox/internal/config"
	"github.com/BriefJarl/goboxd-sandbox/internal/runner"
	"github.com/BriefJarl/goboxd-sandbox/internal/sandbox"
	"github.com/BriefJarl/goboxd-sandbox/internal/security"
)

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}

func RunHandler(w http.ResponseWriter, r *http.Request) {

	r.Body = http.MaxBytesReader(
		w,
		r.Body,
		256*1024,
	)

	var req RunRequest

	start := time.Now()

	requestID, _ := r.Context().Value(RequestIDKey).(string)

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		WriteError(
			w,
			http.StatusBadRequest,
			"bad_json",
			"invalid JSON request body",
		)
		return
	}

	registry, err := config.LoadRegistry("configs/languages.yaml")

	if err != nil {
		log.Println("registry load failed:", err)
	}

	if err != nil {
		WriteError(
			w,
			http.StatusInternalServerError,
			"internal_error",
			"failed to load language registry",
		)
		return
	}

	secReq := security.RunRequest{
		Language: req.Language,
		Source:   req.Source,
	}

	for _, t := range req.Tests {
		secReq.Tests = append(secReq.Tests, security.TestCase{
			Stdin:          t.Stdin,
			ExpectedStdout: t.ExpectedStdout,
		})
	}

	err = security.ValidateRunRequest(&secReq, registry)
	if err != nil {
		WriteError(
			w,
			http.StatusBadRequest,
			"validation_error",
			err.Error(),
		)
		return
	}

	lang, err := registry.Get(req.Language)
	if err != nil {
		WriteError(
			w,
			http.StatusBadRequest,
			"unknown_language",
			err.Error(),
		)
		return
	}

	ws, err := sandbox.NewWorkspace(
		lang.SourceFilename,
		req.Source,
	)

	if err != nil {
		WriteError(
			w,
			http.StatusInternalServerError,
			"workspace_creation_failed",
			err.Error(),
		)
		return
	}

	defer ws.Cleanup()

	var tests []runner.TestCase

	for _, t := range req.Tests {
		tests = append(tests, runner.TestCase{
			Stdin:          t.Stdin,
			ExpectedStdout: t.ExpectedStdout,
		})
	}

	results := runner.ExecuteTests(
		req.Language,
		ws,
		tests,
	)

	resp := map[string]interface{}{
		"results": results,
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(resp)

	log.Printf(
		`{"request_id":"%s","language":"%s","duration_ms":%d}`,
		requestID,
		req.Language,
		time.Since(start).Milliseconds(),
	)
}
