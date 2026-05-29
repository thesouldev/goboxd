package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/thesouldev/goboxd/internal/executor"
)

func loadTestConfig(t *testing.T) {
	t.Helper()
	config := `
languages:
  python:
    extension: ".py"
    run: ["python3", "{file}"]
  bash:
    extension: ".sh"
    run: ["bash", "{file}"]
  node:
    extension: ".js"
    run: ["node", "{file}"]
  c:
    extension: ".c"
    compile: ["gcc", "-o", "{out}", "{file}"]
    run: ["{out}"]
  cpp:
    extension: ".cpp"
    compile: ["g++", "-o", "{out}", "{file}"]
    run: ["{out}"]
  java:
    extension: ".java"
    filename: "Main.java"
    compile: ["javac", "{file}"]
    run: ["java", "-cp", "{dir}", "Main"]
`
	dir := t.TempDir()
	path := filepath.Join(dir, "languages.yaml")
	os.WriteFile(path, []byte(config), 0644)
	executor.LoadConfig(path)
}

func TestRunHandler(t *testing.T) {
	loadTestConfig(t)

	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
	}{
		{"GET returns 405", http.MethodGet, "", http.StatusMethodNotAllowed},
		{"empty body returns 400", http.MethodPost, "", http.StatusBadRequest},
		{"bad JSON returns 400", http.MethodPost, "not json", http.StatusBadRequest},
		{"missing language returns 400", http.MethodPost, `{"code":"print(1)"}`, http.StatusBadRequest},
		{"missing code returns 400", http.MethodPost, `{"language":"python"}`, http.StatusBadRequest},
		{"unsupported language returns 400", http.MethodPost, `{"language":"brainfuck","code":"+."}`, http.StatusBadRequest},
		{"valid request returns 200", http.MethodPost, `{"language":"python","code":"print(1)"}`, http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req *http.Request
			if tt.body != "" {
				req = httptest.NewRequest(tt.method, "/run", bytes.NewBufferString(tt.body))
				req.Header.Set("Content-Type", "application/json")
			} else {
				req = httptest.NewRequest(tt.method, "/run", nil)
			}

			rec := httptest.NewRecorder()
			RunHandler(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
		})
	}
}

func TestRunHandler_ResponseContentType(t *testing.T) {
	loadTestConfig(t)
	body := `{"language":"python","code":"print(1)"}`
	req := httptest.NewRequest(http.MethodPost, "/run", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	RunHandler(rec, req)

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
}

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	HealthHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "OK" {
		t.Errorf("body = %q, want OK", rec.Body.String())
	}
}

func TestReadyHandler(t *testing.T) {
	loadTestConfig(t)
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	ReadyHandler(rec, req)

	// Should return JSON with ready status and runtimes list.
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var resp readyResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Runtimes) == 0 {
		t.Error("expected at least one runtime in response")
	}
}
