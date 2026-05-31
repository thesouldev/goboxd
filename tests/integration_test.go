package tests

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aditya-191005/goboxd/internal/api"
	"github.com/aditya-191005/goboxd/internal/config"
	"github.com/aditya-191005/goboxd/internal/models"
	"github.com/aditya-191005/goboxd/internal/queue"
	"github.com/aditya-191005/goboxd/internal/store"
	"github.com/aditya-191005/goboxd/internal/util"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testServer *httptest.Server
var appStore *store.Store

func TestMain(m *testing.M) {
	// Initialize test server
	configPath := filepath.Join(util.GetProjectRoot(), "configs", "languages.yaml")

	logger := zerolog.New(io.Discard)

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		panic("failed to load config: " + err.Error())
	}

	registry := config.BuildRegistry(cfg)
	appStore = store.New()
	jobQueue := queue.New(100, appStore, registry)

	// Start 4 test workers
	for i := 0; i < 4; i++ {
		go queue.StartWorker(i, jobQueue, logger)
	}

	appCtx := &api.AppContext{
		Registry: registry,
		Queue:    jobQueue,
		Store:    appStore,
	}

	r := api.Routes(appCtx)
	testServer = httptest.NewServer(r)

	code := m.Run()

	testServer.Close()
	os.Exit(code)
}

func submitAndPollJob(t *testing.T, req models.RunRequest, maxWait time.Duration) models.JobResult {
	bodyBytes, err := json.Marshal(req)
	require.NoError(t, err)

	resp, err := http.Post(testServer.URL+"/run", "application/json", bytes.NewBuffer(bodyBytes))
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)

	var runResp map[string]string
	err = json.NewDecoder(resp.Body).Decode(&runResp)
	require.NoError(t, err)

	jobID := runResp["job_id"]
	require.NotEmpty(t, jobID)

	// Poll job status until it is finished
	start := time.Now()
	for time.Since(start) < maxWait {
		getResp, err := http.Get(testServer.URL + "/jobs/" + jobID)
		require.NoError(t, err)
		defer getResp.Body.Close()

		require.Equal(t, http.StatusOK, getResp.StatusCode)

		var result models.JobResult
		err = json.NewDecoder(getResp.Body).Decode(&result)
		require.NoError(t, err)

		if result.Status != models.JobQueued && result.Status != models.JobRunning {
			return result
		}

		time.Sleep(100 * time.Millisecond)
	}

	t.Fatalf("job %s timed out polling", jobID)
	return models.JobResult{}
}

func TestPythonSuccess(t *testing.T) {
	req := models.RunRequest{
		Language: "py3",
		Source:   "import sys\nname = sys.stdin.read().strip()\nprint(f'Hello, {name}!')",
		Tests: []models.TestCase{
			{
				Stdin:          "Alice",
				ExpectedStdout: "Hello, Alice!",
			},
			{
				Stdin:          "Bob",
				ExpectedStdout: "Hello, Bob!",
			},
		},
	}

	result := submitAndPollJob(t, req, 15*time.Second)
	assert.Equal(t, models.JobAccepted, result.Status)
	assert.True(t, result.Passed)
	assert.Equal(t, 2, len(result.TestCases))
	assert.Equal(t, models.JobAccepted, result.TestCases[0].Status)
	assert.Equal(t, "Hello, Alice!", result.TestCases[0].Actual)
}

func TestNodeSuccess(t *testing.T) {
	req := models.RunRequest{
		Language: "node",
		Source:   "const fs = require('fs');\nconst name = fs.readFileSync(0, 'utf-8').trim();\nconsole.log(`Hello, ${name}!`);",
		Tests: []models.TestCase{
			{
				Stdin:          "World",
				ExpectedStdout: "Hello, World!",
			},
		},
	}

	result := submitAndPollJob(t, req, 15*time.Second)
	assert.Equal(t, models.JobAccepted, result.Status)
	assert.True(t, result.Passed)
	assert.Equal(t, 1, len(result.TestCases))
	assert.Equal(t, models.JobAccepted, result.TestCases[0].Status)
	assert.Equal(t, "Hello, World!", result.TestCases[0].Actual)
}

func TestCppCompileAndRun(t *testing.T) {
	req := models.RunRequest{
		Language: "cpp",
		Source: `#include <iostream>
#include <string>
using namespace std;
int main() {
    string name;
    if (cin >> name) {
        cout << "Hello, " << name << "!" << endl;
    }
    return 0;
}`,
		Tests: []models.TestCase{
			{
				Stdin:          "Compiler",
				ExpectedStdout: "Hello, Compiler!",
			},
		},
	}

	result := submitAndPollJob(t, req, 20*time.Second)
	assert.Equal(t, models.JobAccepted, result.Status)
	assert.True(t, result.Passed)
	assert.Equal(t, 1, len(result.TestCases))
	assert.Equal(t, models.JobAccepted, result.TestCases[0].Status)
}

func TestCppCompileFailure(t *testing.T) {
	req := models.RunRequest{
		Language: "cpp",
		Source:   `int main() { return incorrect_syntax; }`,
		Tests: []models.TestCase{
			{
				Stdin:          "",
				ExpectedStdout: "",
			},
		},
	}

	result := submitAndPollJob(t, req, 20*time.Second)
	assert.Equal(t, models.JobBuildFailed, result.Status)
	assert.False(t, result.Passed)
	assert.Contains(t, result.Stderr, "error:")
	assert.Equal(t, "compilation failed", result.Error)
}

func TestWrongAnswer(t *testing.T) {
	req := models.RunRequest{
		Language: "py3",
		Source:   "print('incorrect')",
		Tests: []models.TestCase{
			{
				Stdin:          "",
				ExpectedStdout: "correct",
			},
		},
	}

	result := submitAndPollJob(t, req, 15*time.Second)
	assert.Equal(t, models.JobWrongOutput, result.Status)
	assert.False(t, result.Passed)
	assert.Equal(t, 1, len(result.TestCases))
	assert.Equal(t, models.JobWrongOutput, result.TestCases[0].Status)
}

func TestRuntimeCrash(t *testing.T) {
	req := models.RunRequest{
		Language: "py3",
		Source:   "raise RuntimeError('crashed')",
		Tests: []models.TestCase{
			{
				Stdin:          "",
				ExpectedStdout: "",
			},
		},
	}

	result := submitAndPollJob(t, req, 15*time.Second)
	assert.Equal(t, models.JobRuntimeError, result.Status)
	assert.False(t, result.Passed)
	assert.Contains(t, result.Stderr, "RuntimeError")
}

func TestTimeout(t *testing.T) {
	req := models.RunRequest{
		Language: "py3",
		Source:   "import time\nwhile True:\n    time.sleep(1)",
		Run: &models.PhaseConfig{
			Limits: &models.Limits{
				WallTimeS: 2,
			},
		},
		Tests: []models.TestCase{
			{
				Stdin:          "",
				ExpectedStdout: "",
			},
		},
	}

	result := submitAndPollJob(t, req, 15*time.Second)
	assert.Equal(t, models.JobTimeExceeded, result.Status)
	assert.False(t, result.Passed)
}

func TestOutputOverflow(t *testing.T) {
	req := models.RunRequest{
		Language: "py3",
		Source:   "import sys\nprint('A' * 100000)\nsys.stdout.flush()",
		Tests: []models.TestCase{
			{
				Stdin:          "",
				ExpectedStdout: "",
			},
		},
	}

	result := submitAndPollJob(t, req, 15*time.Second)
	// Output size limit is 64KB, 100k chars exceeds it, causing io.EOF returning runtime error or limit exceeded
	assert.Equal(t, models.JobRuntimeError, result.Status)
	assert.False(t, result.Passed)
	assert.Contains(t, result.Error, "limit exceeded")
}

func TestUnsupportedLanguage(t *testing.T) {
	req := models.RunRequest{
		Language: "rust",
		Source:   "fn main() {}",
		Tests: []models.TestCase{
			{
				Stdin:          "",
				ExpectedStdout: "",
			},
		},
	}

	bodyBytes, err := json.Marshal(req)
	require.NoError(t, err)

	resp, err := http.Post(testServer.URL+"/run", "application/json", bytes.NewBuffer(bodyBytes))
	require.NoError(t, err)
	defer resp.Body.Close()

	// Should return Bad Request 400 for unconfigured language
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var runResp map[string]map[string]string
	err = json.NewDecoder(resp.Body).Decode(&runResp)
	require.NoError(t, err)
	assert.Equal(t, "unknown_language", runResp["error"]["code"])
}

func TestFlagValidation(t *testing.T) {
	// Forbidden compile flag
	req := models.RunRequest{
		Language: "cpp",
		Source:   "int main() {}",
		Build: &models.PhaseConfig{
			Flags: []string{"-fplugin=/bad/path"},
		},
		Tests: []models.TestCase{
			{
				Stdin:          "",
				ExpectedStdout: "",
			},
		},
	}

	bodyBytes, err := json.Marshal(req)
	require.NoError(t, err)

	resp, err := http.Post(testServer.URL+"/run", "application/json", bytes.NewBuffer(bodyBytes))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var runResp map[string]map[string]string
	err = json.NewDecoder(resp.Body).Decode(&runResp)
	require.NoError(t, err)
	assert.Equal(t, "validation_error", runResp["error"]["code"])
	assert.Contains(t, runResp["error"]["message"], "forbidden compile flag")
}

func TestMetricsPrometheus(t *testing.T) {
	resp, err := http.Get(testServer.URL + "/metrics")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "text/plain")

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	bodyStr := string(body)

	assert.Contains(t, bodyStr, "goboxd_jobs_total")
	assert.Contains(t, bodyStr, "goboxd_active_workers")
	assert.Contains(t, bodyStr, "goboxd_queue_depth")
}
