package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthCheck(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(rw http.ResponseWriter, r *http.Request) {
		rw.WriteHeader(http.StatusOK)
		_, _ = rw.Write([]byte("ok"))
	})

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got: %d", w.Code)
	}
}

func TestPythonTaskExecution(t *testing.T) {
	payload := CodePayload{
		Lang: "python",
		Code: "print('test_verify_ok')",
	}

	marshaled, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/run", bytes.NewReader(marshaled))
	w := httptest.NewRecorder()

	runHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("endpoint rejected request: %d", w.Code)
	}

	var res ExecResult
	if err := json.NewDecoder(w.Body).Decode(&res); err != nil {
		t.Fatalf("failed to decode execution body: %v", err)
	}

	if !strings.Contains(res.Stdout, "test_verify_ok") {
		t.Errorf("stdout output sequence mismatch: %q", res.Stdout)
	}
}
