package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRunHandler(t *testing.T) {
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
