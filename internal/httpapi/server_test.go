package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mohitgitgeek/goboxd/internal/model"
)

type fakeExecutor struct{}

func (fakeExecutor) Execute(context.Context, model.ExecuteRequest) (model.ExecuteResponse, error) {
	return model.ExecuteResponse{Stdout: "2\n", ExitCode: 0}, nil
}

func TestHealthAndLanguages(t *testing.T) {
	server := NewServer(fakeExecutor{}, Config{Address: ":0", MaxConcurrent: 1})
	for _, path := range []string{"/healthz", "/readyz", "/v1/languages"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		server.Handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s status=%d", path, response.Code)
		}
	}
}

func TestExecuteRejectsUnknownFields(t *testing.T) {
	server := NewServer(fakeExecutor{}, Config{MaxConcurrent: 1})
	request := httptest.NewRequest(http.MethodPost, "/v1/execute", strings.NewReader(`{"unknown":true}`))
	response := httptest.NewRecorder()
	server.Handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest { t.Fatalf("status=%d", response.Code) }
}

func TestExecutePassesRequestToExecutor(t *testing.T) {
	server := NewServer(fakeExecutor{}, Config{MaxConcurrent: 1})
	request := httptest.NewRequest(http.MethodPost, "/v1/execute", strings.NewReader(`{"language":"python3","files":[{"name":"main.py","content":"print(1+1)"}]}`))
	response := httptest.NewRecorder()
	server.Handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK { t.Fatalf("status=%d body=%s", response.Code, response.Body.String()) }
	if !strings.Contains(response.Body.String(), "\"stdout\":\"2\\n\"") { t.Fatalf("body=%s", response.Body.String()) }
}
