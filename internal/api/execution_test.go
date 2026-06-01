package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	"goboxd/internal/config"
	"goboxd/internal/runner"
)

func TestHandleRunExecutesPython3Request(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is required for the py3 API execution smoke test")
	}

	cfg := config.Default()
	cfg.JailRoot = t.TempDir()
	server := NewServer(cfg, nil)
	server.runner = runner.NewLocalRunner(cfg.JailRoot, cfg.MaxCapturedStdoutBytes, cfg.MaxCapturedStderrBytes)

	body := mustJSON(t, RunRequest{
		Language: "py3",
		Source:   "print(1)",
		Tests: []RunTestRequest{{
			ExpectedStdout: executionStringPtr("1\n"),
		}},
	})
	request := httptest.NewRequest(http.MethodPost, "/run", bytes.NewReader(body))
	response := httptest.NewRecorder()

	server.handleRun(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", response.Code, http.StatusOK, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"status":"accepted"`) {
		t.Fatalf("response body %q does not contain accepted status", response.Body.String())
	}
	assertJailRootEmpty(t, cfg.JailRoot)
}

func TestHandleRunExecutesCXXRequest(t *testing.T) {
	if _, err := exec.LookPath("g++"); err != nil {
		t.Skip("g++ is required for the cpp API execution smoke test")
	}

	cfg := config.Default()
	cfg.JailRoot = t.TempDir()
	server := NewServer(cfg, nil)
	server.runner = runner.NewLocalRunner(cfg.JailRoot, cfg.MaxCapturedStdoutBytes, cfg.MaxCapturedStderrBytes)

	body := mustJSON(t, RunRequest{
		Language: "cpp",
		Source:   "#include <iostream>\nint main(){ std::cout << 1 << std::endl; }\n",
		Tests: []RunTestRequest{{
			ExpectedStdout: executionStringPtr("1\n"),
		}},
	})
	request := httptest.NewRequest(http.MethodPost, "/run", bytes.NewReader(body))
	response := httptest.NewRecorder()

	server.handleRun(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", response.Code, http.StatusOK, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"status":"accepted"`) {
		t.Fatalf("response body %q does not contain accepted status", response.Body.String())
	}
	assertJailRootEmpty(t, cfg.JailRoot)
}

func TestHandleRunReturnsSandboxErrorWhenNSJailCannotStart(t *testing.T) {
	cfg := config.Default()
	cfg.JailRoot = t.TempDir()
	server := NewServer(cfg, nil)
	server.runner = runner.NewSandboxedRunnerWithBinary(
		cfg.JailRoot,
		cfg.MaxCapturedStdoutBytes,
		cfg.MaxCapturedStderrBytes,
		"goboxd-missing-nsjail",
	)

	body := mustJSON(t, RunRequest{
		Language: "py3",
		Source:   "print(1)",
		Tests: []RunTestRequest{{
			ExpectedStdout: executionStringPtr("1\n"),
		}},
	})
	request := httptest.NewRequest(http.MethodPost, "/run", bytes.NewReader(body))
	response := httptest.NewRecorder()

	server.handleRun(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d; body=%s", response.Code, http.StatusInternalServerError, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), ErrorSandbox) {
		t.Fatalf("response body %q does not contain %q", response.Body.String(), ErrorSandbox)
	}
	assertJailRootEmpty(t, cfg.JailRoot)
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()

	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	return data
}

func executionStringPtr(value string) *string {
	return &value
}

func assertJailRootEmpty(t *testing.T, root string) {
	t.Helper()

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("ReadDir returned error: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("jail root has %d entries after /run, want 0", len(entries))
	}
}
