//go:build integration

package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mohitgitgeek/goboxd/internal/execution"
	"github.com/mohitgitgeek/goboxd/internal/httpapi"
	"github.com/mohitgitgeek/goboxd/internal/model"
)

type contractExecutor struct{}

func (contractExecutor) Execute(_ context.Context, request model.ExecuteRequest) (model.ExecuteResponse, error) {
	if request.Language != "python3" || len(request.Files) != 1 || request.Files[0].Name != "main.py" {
		return model.ExecuteResponse{}, context.Canceled
	}
	return model.ExecuteResponse{Stdout: "2\n", ExitCode: 0}, nil
}

func TestExecuteContract(t *testing.T) {
	server := httpapi.NewServer(contractExecutor{}, httpapi.Config{MaxConcurrent: 1})
	request := httptest.NewRequest(http.MethodPost, "/v1/execute", strings.NewReader(`{"language":"python3","files":[{"name":"main.py","content":"print(1 + 1)"}]}`))
	response := httptest.NewRecorder()
	server.Handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK { t.Fatalf("status=%d body=%s", response.Code, response.Body.String()) }
}

var _ execution.Executor = contractExecutor{}
