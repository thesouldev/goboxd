package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestRunHandlerPythonAccepted(t *testing.T) {
	err := os.Chdir("../..")
	if err != nil {
		t.Fatalf("failed to change directory: %v", err)
	}

	reqBody := RunRequest{
		Language: "py3",
		Source:   "print('hello')",
		Tests: []TestCase{
			{
				Stdin:          "",
				ExpectedStdout: "hello",
			},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/run",
		bytes.NewBuffer(body),
	)

	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	RunHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	response := rr.Body.String()

	if !bytes.Contains([]byte(response), []byte("accepted")) {
		t.Fatalf("expected accepted response, got %s", response)
	}
}
