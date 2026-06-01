package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"goboxd/internal/config"
	"goboxd/internal/runner"
)

func TestHandleRunDelegatesToRunner(t *testing.T) {
	cfg := config.Default()
	cfg.JailRoot = t.TempDir()
	server := NewServer(cfg, nil)
	fake := &fakeRunExecutor{
		result: runner.Result{
			Status: runner.TopLevelStatusAccepted,
			Build:  runner.BuildResult{Status: runner.BuildStatusOK},
			Tests: []runner.TestResult{{
				Status:       runner.TestStatusAccepted,
				Stdout:       "1\n",
				MemoryPeakKB: 0,
			}},
		},
	}
	server.runner = fake

	body := `{"language":"py3","source":"print(1)","tests":[{"expected_stdout":"1\n"}]}`
	request := httptest.NewRequest(http.MethodPost, "/run", strings.NewReader(body))
	response := httptest.NewRecorder()

	server.handleRun(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", response.Code, http.StatusOK, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"status":"accepted"`) {
		t.Fatalf("response body %q does not contain accepted status", response.Body.String())
	}
	if fake.calls != 1 {
		t.Fatalf("runner calls = %d, want 1", fake.calls)
	}
	if fake.request.Language.ID != "py3" {
		t.Fatalf("runner language = %q, want py3", fake.request.Language.ID)
	}
	if fake.request.SourceFilename != "main.py" {
		t.Fatalf("runner source filename = %q, want main.py", fake.request.SourceFilename)
	}
	if len(fake.request.Tests) != 1 || fake.request.Tests[0].ExpectedStdout != "1\n" {
		t.Fatalf("runner tests = %+v, want expected stdout 1 newline", fake.request.Tests)
	}
}

func TestHandleRunReturnsWorkspaceErrorWhenRootCannotBeCreated(t *testing.T) {
	rootFile, err := os.CreateTemp(t.TempDir(), "root-file-")
	if err != nil {
		t.Fatalf("CreateTemp returned error: %v", err)
	}
	if err := rootFile.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}

	cfg := config.Default()
	cfg.JailRoot = rootFile.Name()
	server := NewServer(cfg, nil)

	body := `{"language":"py3","source":"print(1)","tests":[{"expected_stdout":"1\n"}]}`
	request := httptest.NewRequest(http.MethodPost, "/run", strings.NewReader(body))
	response := httptest.NewRecorder()

	server.handleRun(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d; body=%s", response.Code, http.StatusInternalServerError, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), ErrorWorkspace) {
		t.Fatalf("response body %q does not contain %q", response.Body.String(), ErrorWorkspace)
	}
}

type fakeRunExecutor struct {
	calls   int
	request runner.Request
	result  runner.Result
	err     error
}

func (f *fakeRunExecutor) Run(_ context.Context, request runner.Request) (runner.Result, error) {
	f.calls++
	f.request = request
	return f.result, f.err
}
