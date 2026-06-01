package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/thesouldev/goboxd/internal/config"
	"github.com/thesouldev/goboxd/internal/language"
	"github.com/thesouldev/goboxd/internal/models"
	"github.com/thesouldev/goboxd/internal/runner"
)

func testHandler() *Handler {
	reg := language.NewRegistry([]config.LanguageEntry{
		{
			ID:                    "python",
			Name:                  "Python 3",
			Type:                  "interpreted",
			SourceExt:             ".py",
			DefaultSourceFilename: "solution.py",
			RunCmd:                []string{"python3", "{source}"},
			DefaultLimits:         config.LimitsConfig{WallTimeS: 5, MemoryKB: 262144, MaxProcesses: 64},
		},
	})
	exec := runner.New("/usr/local/bin/nsjail")
	return NewHandler(reg, exec)
}

func TestHealthz_Returns200(t *testing.T) {
	h := testHandler()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	h.Healthz(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("expected status 'ok', got %q", body["status"])
	}
}

func TestHealthz_ContentType(t *testing.T) {
	h := testHandler()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	h.Healthz(rec, req)

	ct := rec.Header().Get("Content-Type")
	if !strings.Contains(ct, "application/json") {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}
}

func TestRun_InvalidJSON(t *testing.T) {
	h := testHandler()
	req := httptest.NewRequest(http.MethodPost, "/run", strings.NewReader("{invalid"))
	rec := httptest.NewRecorder()

	h.Run(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestRun_MissingLanguage(t *testing.T) {
	h := testHandler()
	body, _ := json.Marshal(map[string]string{"source": "print(1)"})
	req := httptest.NewRequest(http.MethodPost, "/run", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	h.Run(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestRun_UnsupportedLanguage(t *testing.T) {
	h := testHandler()
	body, _ := json.Marshal(map[string]interface{}{
		"language": "rust",
		"source":   "fn main() {}",
	})
	req := httptest.NewRequest(http.MethodPost, "/run", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	h.Run(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}

	var resp models.ErrorResponse
	json.NewDecoder(rec.Body).Decode(&resp)
	if !strings.Contains(resp.Error.Message, "unsupported language") {
		t.Errorf("expected 'unsupported language' error, got %q", resp.Error.Message)
	}
}

func TestRun_MissingSource(t *testing.T) {
	h := testHandler()
	body, _ := json.Marshal(map[string]interface{}{
		"language": "python",
	})
	req := httptest.NewRequest(http.MethodPost, "/run", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	h.Run(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestRouter_MethodNotAllowed(t *testing.T) {
	h := testHandler()
	router := NewRouter(h, 512*1024)

	// GET /run should get 405
	req := httptest.NewRequest(http.MethodGet, "/run", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405 for GET /run, got %d", rec.Code)
	}
}

func TestRouter_HealthzRoute(t *testing.T) {
	h := testHandler()
	router := NewRouter(h, 512*1024)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
}
