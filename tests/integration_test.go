//go:build integration

package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/thesouldev/goboxd/internal/models"
)

// getBaseURL returns the URL of the running goboxd service to test against.
func getBaseURL() string {
	if url := os.Getenv("GOBOXD_URL"); url != "" {
		return url
	}
	return "http://localhost:8080"
}

func waitForService(t *testing.T, url string) {
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := client.Get(url + "/healthz")
		if err == nil && resp.StatusCode == http.StatusOK {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
	t.Fatalf("Service at %s did not become healthy in time", url)
}

func TestEndToEnd_Python(t *testing.T) {
	baseURL := getBaseURL()
	waitForService(t, baseURL)

	reqBody := models.RunRequest{
		Language: "py3",
		Source:   "print('integration test py')",
		Tests: []models.TestCase{
			{Stdin: "", ExpectedStdout: "integration test py\n"},
		},
	}

	bodyBytes, _ := json.Marshal(reqBody)
	resp, err := http.Post(baseURL+"/run", "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", resp.StatusCode)
	}

	var runResp models.RunResponse
	if err := json.NewDecoder(resp.Body).Decode(&runResp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if runResp.Status != "accepted" {
		t.Errorf("Expected overall status 'accepted', got '%s'", runResp.Status)
	}
	if len(runResp.Tests) != 1 {
		t.Fatalf("Expected 1 test result, got %d", len(runResp.Tests))
	}
	if runResp.Tests[0].Status != "accepted" {
		t.Errorf("Expected test status 'accepted', got '%s'", runResp.Tests[0].Status)
	}
}

func TestEndToEnd_Cpp(t *testing.T) {
	baseURL := getBaseURL()
	waitForService(t, baseURL)

	reqBody := models.RunRequest{
		Language: "cpp",
		Source:   "#include <iostream>\nint main() { std::cout << \"integration test cpp\" << std::endl; return 0; }",
		Tests: []models.TestCase{
			{Stdin: "", ExpectedStdout: "integration test cpp\n"},
		},
	}

	bodyBytes, _ := json.Marshal(reqBody)
	resp, err := http.Post(baseURL+"/run", "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", resp.StatusCode)
	}

	var runResp models.RunResponse
	if err := json.NewDecoder(resp.Body).Decode(&runResp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if runResp.Status != "accepted" {
		t.Errorf("Expected overall status 'accepted', got '%s'", runResp.Status)
	}
	if runResp.Build == nil || runResp.Build.Status != "ok" {
		t.Errorf("Expected build status 'ok', got %v", runResp.Build)
	}
	if len(runResp.Tests) != 1 {
		t.Fatalf("Expected 1 test result, got %d", len(runResp.Tests))
	}
	if runResp.Tests[0].Status != "accepted" {
		t.Errorf("Expected test status 'accepted', got '%s'", runResp.Tests[0].Status)
	}
}
