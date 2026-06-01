package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// BaseURL should point to the running service (default localhost:8080)
const BaseURL = "http://localhost:8080"

// Helper function to make HTTP requests
func makeRequest(method, endpoint string, body interface{}) (int, []byte, error) {
	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		reqBody = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(method, BaseURL+endpoint, reqBody)
	if err != nil {
		return 0, nil, err
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, err
	}

	return resp.StatusCode, respBody, nil
}

// TestHealthzReturns200
func TestHealthzReturns200(t *testing.T) {
	status, body, err := makeRequest("GET", "/healthz", nil)
	if err != nil {
		t.Fatalf("GET /healthz failed: %v", err)
	}

	if status != 200 {
		t.Errorf("Expected status 200, got %d", status)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}

	if response["status"] != "ok" {
		t.Errorf("Expected status 'ok', got %v", response["status"])
	}
}

// TestPythonAcceptedCase tests a simple Python program that produces correct output
func TestPythonAcceptedCase(t *testing.T) {
	payload := map[string]interface{}{
		"language": "py3",
		"source":   "print(1)",
		"tests": []map[string]interface{}{
			{
				"expected_stdout": "1\n",
			},
		},
	}

	status, body, err := makeRequest("POST", "/run", payload)
	if err != nil {
		t.Fatalf("POST /run failed: %v", err)
	}

	if status != 200 {
		t.Errorf("Expected status 200, got %d. Response: %s", status, string(body))
	}

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}

	if response["status"] != "accepted" {
		t.Errorf("Expected status 'accepted', got %v. Response: %s", response["status"], string(body))
	}

	// Check build status
	build, ok := response["build"].(map[string]interface{})
	if !ok {
		t.Fatalf("Build field is not a map")
	}

	if build["status"] != "ok" {
		t.Errorf("Expected build status 'ok', got %v", build["status"])
	}

	// Check test result
	tests, ok := response["tests"].([]interface{})
	if !ok {
		t.Fatalf("Tests field is not an array")
	}

	if len(tests) != 1 {
		t.Errorf("Expected 1 test result, got %d", len(tests))
	}

	testResult, ok := tests[0].(map[string]interface{})
	if !ok {
		t.Fatalf("Test result is not a map")
	}

	if testResult["status"] != "accepted" {
		t.Errorf("Expected test status 'accepted', got %v", testResult["status"])
	}

	if testResult["stdout"] != "1\n" {
		t.Errorf("Expected stdout '1\\n', got %v", testResult["stdout"])
	}
}

// TestPythonWrongOutputCase tests a Python program with incorrect output
func TestPythonWrongOutputCase(t *testing.T) {
	payload := map[string]interface{}{
		"language": "py3",
		"source":   "print(2)",
		"tests": []map[string]interface{}{
			{
				"expected_stdout": "1\n",
			},
		},
	}

	status, body, err := makeRequest("POST", "/run", payload)
	if err != nil {
		t.Fatalf("POST /run failed: %v", err)
	}

	if status != 200 {
		t.Errorf("Expected status 200, got %d", status)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}

	if response["status"] != "wrong_output" {
		t.Errorf("Expected status 'wrong_output', got %v", response["status"])
	}

	tests, ok := response["tests"].([]interface{})
	if !ok {
		t.Fatalf("Tests field is not an array")
	}

	testResult, ok := tests[0].(map[string]interface{})
	if !ok {
		t.Fatalf("Test result is not a map")
	}

	if testResult["status"] != "wrong_output" {
		t.Errorf("Expected test status 'wrong_output', got %v", testResult["status"])
	}

	if testResult["stdout"] != "2\n" {
		t.Errorf("Expected stdout '2\\n', got %v", testResult["stdout"])
	}
}

// TestCppAcceptedCase tests C++ compilation and execution with correct output
func TestCppAcceptedCase(t *testing.T) {
	payload := map[string]interface{}{
		"language": "cpp",
		"source":   "#include <iostream>\nint main(){ std::cout << 1 << std::endl; return 0; }",
		"tests": []map[string]interface{}{
			{
				"expected_stdout": "1\n",
			},
		},
	}

	status, body, err := makeRequest("POST", "/run", payload)
	if err != nil {
		t.Fatalf("POST /run failed: %v", err)
	}

	if status != 200 {
		t.Errorf("Expected status 200, got %d. Response: %s", status, string(body))
	}

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}

	if response["status"] != "accepted" {
		t.Errorf("Expected status 'accepted', got %v. Response: %s", response["status"], string(body))
	}

	// Check build status
	build, ok := response["build"].(map[string]interface{})
	if !ok {
		t.Fatalf("Build field is not a map")
	}

	if build["status"] != "ok" {
		t.Errorf("Expected build status 'ok', got %v", build["status"])
	}

	// Build should have taken some time
	durationMs, ok := build["duration_ms"].(float64)
	if !ok {
		t.Errorf("Build duration_ms is not a number")
	}

	if durationMs <= 0 {
		t.Errorf("Expected positive build duration, got %v", durationMs)
	}

	// Check test result
	tests, ok := response["tests"].([]interface{})
	if !ok {
		t.Fatalf("Tests field is not an array")
	}

	testResult, ok := tests[0].(map[string]interface{})
	if !ok {
		t.Fatalf("Test result is not a map")
	}

	if testResult["status"] != "accepted" {
		t.Errorf("Expected test status 'accepted', got %v", testResult["status"])
	}

	if testResult["stdout"] != "1\n" {
		t.Errorf("Expected stdout '1\\n', got %v", testResult["stdout"])
	}
}

// TestCppBuildFailureCase tests C++ with a compilation error
func TestCppBuildFailureCase(t *testing.T) {
	payload := map[string]interface{}{
		"language": "cpp",
		"source":   "#include <iostream>\nint main(){ std::cout << \"missing semicolon\" return 0; }",
		"tests": []map[string]interface{}{
			{
				"expected_stdout": "missing semicolon\n",
			},
		},
	}

	status, body, err := makeRequest("POST", "/run", payload)
	if err != nil {
		t.Fatalf("POST /run failed: %v", err)
	}

	if status != 200 {
		t.Errorf("Expected status 200, got %d", status)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}

	if response["status"] != "build_failed" {
		t.Errorf("Expected top-level status 'build_failed', got %v. Response: %s", response["status"], string(body))
	}

	// Check build status
	build, ok := response["build"].(map[string]interface{})
	if !ok {
		t.Fatalf("Build field is not a map")
	}

	if build["status"] != "failed" {
		t.Errorf("Expected build status 'failed', got %v", build["status"])
	}

	// Check that tests are marked as not_executed
	tests, ok := response["tests"].([]interface{})
	if !ok {
		t.Fatalf("Tests field is not an array")
	}

	if len(tests) != 1 {
		t.Errorf("Expected 1 test result, got %d", len(tests))
	}

	testResult, ok := tests[0].(map[string]interface{})
	if !ok {
		t.Fatalf("Test result is not a map")
	}

	if testResult["status"] != "not_executed" {
		t.Errorf("Expected test status 'not_executed', got %v", testResult["status"])
	}
}

// TestUnknownLanguageReturns400
func TestUnknownLanguageReturns400(t *testing.T) {
	payload := map[string]interface{}{
		"language": "unknown",
		"source":   "print('hello')",
		"tests": []map[string]interface{}{
			{
				"expected_stdout": "hello\n",
			},
		},
	}

	status, body, err := makeRequest("POST", "/run", payload)
	if err != nil {
		t.Fatalf("POST /run failed: %v", err)
	}

	if status != 400 {
		t.Errorf("Expected status 400, got %d", status)
	}

	code := getErrorCode(t, body)
	if code != "unknown_language" {
		t.Errorf("Expected error code 'unknown_language', got %v", code)
	}
}

// TestInvalidFilenameReturns400
func TestInvalidFilenameReturns400(t *testing.T) {
	payload := map[string]interface{}{
		"language":        "py3",
		"source":          "print(1)",
		"source_filename": "../../../etc/passwd",
		"tests": []map[string]interface{}{
			{
				"expected_stdout": "1\n",
			},
		},
	}

	status, body, err := makeRequest("POST", "/run", payload)
	if err != nil {
		t.Fatalf("POST /run failed: %v", err)
	}

	if status != 400 {
		t.Errorf("Expected status 400, got %d", status)
	}

	code := getErrorCode(t, body)
	if code != "invalid_filename" {
		t.Errorf("Expected error code 'invalid_filename', got %v", code)
	}
}

// TestDisallowedCppFlagReturns400
func TestDisallowedCppFlagReturns400(t *testing.T) {
	payload := map[string]interface{}{
		"language": "cpp",
		"source":   "#include <iostream>\nint main(){ std::cout << 1 << std::endl; return 0; }",
		"build": map[string]interface{}{
			"flags": []string{"-exec"},
		},
		"tests": []map[string]interface{}{
			{
				"expected_stdout": "1\n",
			},
		},
	}

	status, body, err := makeRequest("POST", "/run", payload)
	if err != nil {
		t.Fatalf("POST /run failed: %v", err)
	}

	if status != 400 {
		t.Errorf("Expected status 400, got %d", status)
	}

	code := getErrorCode(t, body)
	if code != "disallowed_flag" {
		t.Errorf("Expected error code 'disallowed_flag', got %v", code)
	}
}

// TestSourceSizeExceedsLimitReturns400
func TestSourceSizeExceedsLimitReturns400(t *testing.T) {
	// Create a source larger than the limit (256 KiB = 262144 bytes)
	largeSource := strings.Repeat("# padding\n", 30000) + "print(1)"

	payload := map[string]interface{}{
		"language": "py3",
		"source":   largeSource,
		"tests": []map[string]interface{}{
			{
				"expected_stdout": "1\n",
			},
		},
	}

	status, body, err := makeRequest("POST", "/run", payload)
	if err != nil {
		t.Fatalf("POST /run failed: %v", err)
	}

	// Could be 400 (source_too_large) or 413 (request_too_large)
	if status != 400 && status != 413 {
		t.Errorf("Expected status 400 or 413, got %d. Body: %s", status, string(body))
	}

	code := getErrorCode(t, body)
	if code != "source_too_large" && code != "request_too_large" {
		t.Errorf("Expected error code 'source_too_large' or 'request_too_large', got %v", code)
	}
}

// getErrorCode extracts the error code from a nested error response:
// {"error": {"code": "...", "message": "..."}}
func getErrorCode(t *testing.T, body []byte) string {
	t.Helper()

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to parse JSON response: %v. Body: %s", err, string(body))
	}

	errorObj, ok := response["error"].(map[string]interface{})
	if !ok {
		t.Fatalf("Expected 'error' object in response, got: %s", string(body))
	}

	code, ok := errorObj["code"].(string)
	if !ok {
		t.Fatalf("Expected 'code' string in error object, got: %v", errorObj["code"])
	}

	return code
}
