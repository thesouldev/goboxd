package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goboxd/internal/concurrency"
	"github.com/goboxd/internal/config"
)

func newTestServer() *Server {
	reg := &config.Registry{
		Languages: map[string]*config.Language{
			"py3": {
				ID:             "py3",
				Name:           "Python 3",
				SourceFilename: "solution.py",
				Run: config.Step{
					Cmd:  "/usr/bin/python3",
					Args: []string{"{{source}}"},
					Limits: config.Limits{
						WallTimeS:    9,
						MemoryKB:     102400,
						MaxProcesses: 100,
					},
				},
			},
			"cpp": {
				ID:             "cpp",
				Name:           "C++",
				SourceFilename: "solution.cpp",
				Artifact:       "solution",
				Build: &config.Step{
					Cmd:  "/usr/bin/g++",
					Args: []string{"{{flags}}", "-o", "{{artifact}}", "{{source}}"},
					Limits: config.Limits{
						WallTimeS:    30,
						MemoryKB:     1048576,
						MaxProcesses: 100,
					},
					FlagAllowlist: []string{"-O0", "-O1", "-O2", "-O3", "-Wall", "-Wextra", "-std=*"},
				},
				Run: config.Step{
					Cmd: "./{{artifact}}",
					Limits: config.Limits{
						WallTimeS:    3,
						MemoryKB:     524288,
						MaxProcesses: 64,
					},
				},
			},
			"java": {
				ID:                     "java",
				Name:                   "Java",
				SourceFilenameStrategy: "from_request",
				ArtifactFilenameStrategy: "from_request",
				Build: &config.Step{
					Cmd:  "/usr/bin/javac",
					Args: []string{"{{flags}}", "{{source}}"},
					Limits: config.Limits{
						WallTimeS:    30,
						MemoryKB:     524288,
						MaxProcesses: 100,
					},
				},
				Run: config.Step{
					Cmd:  "/usr/bin/java",
					Args: []string{"{{artifact}}"},
					Limits: config.Limits{
						WallTimeS:    6,
						MemoryKB:     524288,
						MaxProcesses: 100,
					},
				},
			},
		},
		Order: []string{"py3", "cpp", "java"},
	}
	sem := concurrency.NewSemaphore(4)
	return NewServer(reg, sem, "0.1.0-test", "abc123")
}

func TestHandleRun_MissingLanguage(t *testing.T) {
	srv := newTestServer()
	body := `{"source":"print('hi')","tests":[{"stdin":"","expected_stdout":"hi\n"}]}`
	req := httptest.NewRequest("POST", "/run", strings.NewReader(body))
	w := httptest.NewRecorder()
	srv.HandleRun(w, req)

	if w.Code != 400 {
		t.Errorf("status = %d, want 400", w.Code)
	}
	var resp ErrorResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error.Code != "missing_field" {
		t.Errorf("error code = %q, want %q", resp.Error.Code, "missing_field")
	}
}

func TestHandleRun_UnknownLanguage(t *testing.T) {
	srv := newTestServer()
	body := `{"language":"fortran","source":"print('hi')","tests":[{"stdin":"","expected_stdout":"hi\n"}]}`
	req := httptest.NewRequest("POST", "/run", strings.NewReader(body))
	w := httptest.NewRecorder()
	srv.HandleRun(w, req)

	if w.Code != 400 {
		t.Errorf("status = %d, want 400", w.Code)
	}
	var resp ErrorResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error.Code != "unknown_language" {
		t.Errorf("error code = %q, want %q", resp.Error.Code, "unknown_language")
	}
}

func TestHandleRun_MissingSource(t *testing.T) {
	srv := newTestServer()
	body := `{"language":"py3","tests":[{"stdin":"","expected_stdout":"hi\n"}]}`
	req := httptest.NewRequest("POST", "/run", strings.NewReader(body))
	w := httptest.NewRecorder()
	srv.HandleRun(w, req)

	if w.Code != 400 {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestHandleRun_MissingTests(t *testing.T) {
	srv := newTestServer()
	body := `{"language":"py3","source":"print('hi')"}`
	req := httptest.NewRequest("POST", "/run", strings.NewReader(body))
	w := httptest.NewRecorder()
	srv.HandleRun(w, req)

	if w.Code != 400 {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestHandleRun_EmptyTests(t *testing.T) {
	srv := newTestServer()
	body := `{"language":"py3","source":"print('hi')","tests":[]}`
	req := httptest.NewRequest("POST", "/run", strings.NewReader(body))
	w := httptest.NewRecorder()
	srv.HandleRun(w, req)

	if w.Code != 400 {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestHandleRun_TooManyTests(t *testing.T) {
	srv := newTestServer()
	tests := make([]TestInput, 51)
	for i := range tests {
		tests[i] = TestInput{Stdin: "", ExpectedStdout: "hi\n"}
	}
	reqBody := RunRequestBody{
		Language: "py3",
		Source:   "print('hi')",
		Tests:    tests,
	}
	data, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/run", bytes.NewReader(data))
	w := httptest.NewRecorder()
	srv.HandleRun(w, req)

	if w.Code != 400 {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestHandleRun_InvalidFilename(t *testing.T) {
	srv := newTestServer()
	body := `{"language":"py3","source":"print('hi')","source_filename":"../evil.py","tests":[{"stdin":"","expected_stdout":"hi\n"}]}`
	req := httptest.NewRequest("POST", "/run", strings.NewReader(body))
	w := httptest.NewRecorder()
	srv.HandleRun(w, req)

	if w.Code != 400 {
		t.Errorf("status = %d, want 400", w.Code)
	}
	var resp ErrorResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error.Code != "invalid_filename" {
		t.Errorf("error code = %q, want %q", resp.Error.Code, "invalid_filename")
	}
}

func TestHandleRun_DisallowedFlag(t *testing.T) {
	srv := newTestServer()
	body := `{"language":"cpp","source":"int main(){}","build":{"flags":["-march=native"]},"tests":[{"stdin":"","expected_stdout":""}]}`
	req := httptest.NewRequest("POST", "/run", strings.NewReader(body))
	w := httptest.NewRecorder()
	srv.HandleRun(w, req)

	if w.Code != 400 {
		t.Errorf("status = %d, want 400", w.Code)
	}
	var resp ErrorResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error.Code != "disallowed_flag" {
		t.Errorf("error code = %q, want %q", resp.Error.Code, "disallowed_flag")
	}
}

func TestHandleRun_JavaMissingSourceFilename(t *testing.T) {
	srv := newTestServer()
	body := `{"language":"java","source":"class Main{}","tests":[{"stdin":"","expected_stdout":""}]}`
	req := httptest.NewRequest("POST", "/run", strings.NewReader(body))
	w := httptest.NewRecorder()
	srv.HandleRun(w, req)

	if w.Code != 400 {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestHandleRun_SourceTooLarge(t *testing.T) {
	srv := newTestServer()
	largeSource := strings.Repeat("x", MaxSourceBytes+1)
	reqBody := RunRequestBody{
		Language: "py3",
		Source:   largeSource,
		Tests:    []TestInput{{Stdin: "", ExpectedStdout: ""}},
	}
	data, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/run", bytes.NewReader(data))
	w := httptest.NewRecorder()
	srv.HandleRun(w, req)

	if w.Code != 400 {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestHandleRun_InvalidJSON(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest("POST", "/run", strings.NewReader("not json"))
	w := httptest.NewRecorder()
	srv.HandleRun(w, req)

	if w.Code != 400 {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestHandleHealthz(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest("GET", "/healthz", nil)
	w := httptest.NewRecorder()
	srv.HandleHealthz(w, req)

	if w.Code != 200 {
		t.Errorf("status = %d, want 200", w.Code)
	}
	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["status"] != "ok" {
		t.Errorf("status = %q, want %q", resp["status"], "ok")
	}
}

func TestCompareOutput(t *testing.T) {
	cases := []struct {
		actual   string
		expected string
		want     string
	}{
		{"hello\n", "hello\n", "accepted"},
		{"hello", "hello", "accepted"},
		{"hello\n", "hello", "output_whitespace_mismatch"},
		{"hello ", "hello", "output_whitespace_mismatch"},
		{"hello\n", "world\n", "wrong_output"},
		{"", "hello", "wrong_output"},
	}
	for _, tc := range cases {
		got := compareOutput(tc.actual, tc.expected)
		if got != tc.want {
			t.Errorf("compareOutput(%q, %q) = %q, want %q", tc.actual, tc.expected, got, tc.want)
		}
	}
}
