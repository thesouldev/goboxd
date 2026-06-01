package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/goboxd/internal/concurrency"
	"github.com/goboxd/internal/config"
	"github.com/goboxd/internal/runner"
	"github.com/goboxd/internal/security"

	"github.com/google/uuid"
)

const (
	MaxSourceBytes      = 256 * 1024 // 256 KiB
	MaxTests            = 50
	MaxTestStdinBytes   = 64 * 1024 // 64 KiB
	MaxTestExpectedBytes = 64 * 1024 // 64 KiB
	MaxBodyBytes        = 512 * 1024 // 512 KiB total request body
)

// Server holds shared state for HTTP handlers.
type Server struct {
	Registry       *config.Registry
	Semaphore      *concurrency.Semaphore
	Version        string
	Commit         string
	GoVersion      string
	JobsTotal      atomic.Int64
	JobsFailedInt  atomic.Int64
	LastIntErrAt   atomic.Value // stores string
}

// NewServer creates a new Server instance.
func NewServer(reg *config.Registry, sem *concurrency.Semaphore, version, commit string) *Server {
	s := &Server{
		Registry:  reg,
		Semaphore: sem,
		Version:   version,
		Commit:    commit,
		GoVersion: runtime.Version(),
	}
	s.LastIntErrAt.Store("")
	return s
}

// --- Request/Response types ---

type RunRequestBody struct {
	Language         string      `json:"language"`
	Source           string      `json:"source"`
	SourceFilename   string      `json:"source_filename,omitempty"`
	ArtifactFilename string      `json:"artifact_filename,omitempty"`
	Build            *StepInput  `json:"build,omitempty"`
	Run              *StepInput  `json:"run,omitempty"`
	Tests            []TestInput `json:"tests"`
}

type StepInput struct {
	Limits *LimitsInput `json:"limits,omitempty"`
	Flags  []string     `json:"flags,omitempty"`
}

type LimitsInput struct {
	WallTimeS    *int `json:"wall_time_s,omitempty"`
	MemoryKB     *int `json:"memory_kb,omitempty"`
	MaxProcesses *int `json:"max_processes,omitempty"`
}

type TestInput struct {
	Stdin          string `json:"stdin"`
	ExpectedStdout string `json:"expected_stdout"`
}

type RunResponse struct {
	Status string          `json:"status"`
	Build  *BuildResponse  `json:"build,omitempty"`
	Tests  []TestResponse  `json:"tests"`
}

type BuildResponse struct {
	Status     string `json:"status"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	DurationMs int64  `json:"duration_ms"`
}

type TestResponse struct {
	Status       string `json:"status"`
	Stdout       string `json:"stdout"`
	Stderr       string `json:"stderr"`
	DurationMs   int64  `json:"duration_ms"`
	MemoryPeakKB int64  `json:"memory_peak_kb"`
}

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// --- Handlers ---

// HandleRun handles POST /run requests.
func (s *Server) HandleRun(w http.ResponseWriter, r *http.Request) {
	requestID := uuid.New().String()
	start := time.Now()

	// HOLE 4: Request size limit at HTTP layer.
	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)

	var req RunRequestBody
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		if strings.Contains(err.Error(), "http: request body too large") {
			writeError(w, http.StatusBadRequest, "body_too_large", "Request body exceeds maximum size")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid_json", fmt.Sprintf("Invalid JSON: %s", err.Error()))
		return
	}

	// Validate language
	if req.Language == "" {
		writeError(w, http.StatusBadRequest, "missing_field", "language is required")
		return
	}
	lang, ok := s.Registry.Languages[req.Language]
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown_language", fmt.Sprintf("Unknown language: %s", req.Language))
		return
	}

	// Validate source
	if req.Source == "" {
		writeError(w, http.StatusBadRequest, "missing_field", "source is required")
		return
	}
	if len(req.Source) > MaxSourceBytes {
		writeError(w, http.StatusBadRequest, "source_too_large", "Source exceeds 256 KiB")
		return
	}

	// Validate tests
	if len(req.Tests) == 0 {
		writeError(w, http.StatusBadRequest, "missing_field", "tests is required and must have at least one entry")
		return
	}
	if len(req.Tests) > MaxTests {
		writeError(w, http.StatusBadRequest, "too_many_tests", fmt.Sprintf("Maximum %d tests allowed", MaxTests))
		return
	}
	for i, t := range req.Tests {
		if len(t.Stdin) > MaxTestStdinBytes {
			writeError(w, http.StatusBadRequest, "test_stdin_too_large", fmt.Sprintf("Test %d stdin exceeds 64 KiB", i))
			return
		}
		if len(t.ExpectedStdout) > MaxTestExpectedBytes {
			writeError(w, http.StatusBadRequest, "test_expected_too_large", fmt.Sprintf("Test %d expected_stdout exceeds 64 KiB", i))
			return
		}
	}

	// Resolve source filename
	sourceFilename := lang.SourceFilename
	if lang.SourceFilenameStrategy == "from_request" {
		if req.SourceFilename == "" {
			writeError(w, http.StatusBadRequest, "missing_field", "source_filename is required for this language")
			return
		}
		sourceFilename = req.SourceFilename
	} else if req.SourceFilename != "" {
		sourceFilename = req.SourceFilename
	}

	// HOLE 1: Validate filename
	if err := security.ValidateFilename(sourceFilename); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_filename", err.Error())
		return
	}

	// Resolve artifact filename
	artifactFilename := lang.Artifact
	if lang.ArtifactFilenameStrategy == "from_request" {
		if req.ArtifactFilename == "" {
			writeError(w, http.StatusBadRequest, "missing_field", "artifact_filename is required for this language")
			return
		}
		artifactFilename = req.ArtifactFilename
	} else if req.ArtifactFilename != "" {
		artifactFilename = req.ArtifactFilename
	}

	if artifactFilename != "" {
		if err := security.ValidateFilename(artifactFilename); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_filename", err.Error())
			return
		}
	}

	// HOLE 3: Validate build flags
	var buildFlags []string
	if req.Build != nil && len(req.Build.Flags) > 0 {
		if lang.Build == nil {
			writeError(w, http.StatusBadRequest, "disallowed_flag", "This language does not support build flags")
			return
		}
		if err := security.ValidateFlags(req.Build.Flags, lang.Build.FlagAllowlist); err != nil {
			writeError(w, http.StatusBadRequest, "disallowed_flag", err.Error())
			return
		}
		buildFlags = req.Build.Flags
	}

	// Resolve limits
	var buildLimits *config.Limits
	if req.Build != nil && req.Build.Limits != nil && lang.Build != nil {
		bl := lang.Build.Limits
		if req.Build.Limits.WallTimeS != nil {
			bl.WallTimeS = *req.Build.Limits.WallTimeS
		}
		if req.Build.Limits.MemoryKB != nil {
			bl.MemoryKB = *req.Build.Limits.MemoryKB
		}
		if req.Build.Limits.MaxProcesses != nil {
			bl.MaxProcesses = *req.Build.Limits.MaxProcesses
		}
		buildLimits = &bl
	}

	var runLimits *config.Limits
	if req.Run != nil && req.Run.Limits != nil {
		rl := lang.Run.Limits
		if req.Run.Limits.WallTimeS != nil {
			rl.WallTimeS = *req.Run.Limits.WallTimeS
		}
		if req.Run.Limits.MemoryKB != nil {
			rl.MemoryKB = *req.Run.Limits.MemoryKB
		}
		if req.Run.Limits.MaxProcesses != nil {
			rl.MaxProcesses = *req.Run.Limits.MaxProcesses
		}
		runLimits = &rl
	}

	// Acquire semaphore slot (blocks until available)
	if err := s.Semaphore.Acquire(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "queue_timeout", "Request cancelled while waiting in queue")
		return
	}
	defer s.Semaphore.Release()

	s.JobsTotal.Add(1)

	// Create jail directory
	// HOLE 5: Unique jail dir with atomic counter + PID + random suffix
	jailDir, err := runner.MakeJailDir()
	if err != nil {
		s.recordInternalError()
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: ErrorDetail{Code: "sandbox_error", Message: "Failed to create sandbox"},
		})
		return
	}
	// HOLE 7: Always cleanup jail directory
	defer os.RemoveAll(jailDir)

	runReq := &runner.RunRequest{
		Language:         lang,
		Source:           req.Source,
		SourceFilename:   sourceFilename,
		ArtifactFilename: artifactFilename,
		BuildFlags:       buildFlags,
		BuildLimits:      buildLimits,
		RunLimits:        runLimits,
	}

	// Build step
	var buildResp *BuildResponse
	if lang.Build != nil {
		buildResult := runner.Build(runReq, jailDir)
		buildResp = &BuildResponse{
			Status:     buildResult.Status,
			Stdout:     buildResult.Stdout,
			Stderr:     buildResult.Stderr,
			DurationMs: buildResult.DurationMs,
		}

		if buildResult.Status != "ok" {
			// Build failed — all tests are not_executed
			tests := make([]TestResponse, len(req.Tests))
			for i := range tests {
				tests[i] = TestResponse{Status: "not_executed"}
			}
			resp := RunResponse{
				Status: "build_failed",
				Build:  buildResp,
				Tests:  tests,
			}
			if buildResult.Status == "internal_error" {
				s.recordInternalError()
			}
			logRequest(requestID, req.Language, resp.Status, buildResp.DurationMs, 0, time.Since(start).Milliseconds())
			writeJSON(w, http.StatusOK, resp)
			return
		}
	}

	// Run tests
	tests := make([]TestResponse, len(req.Tests))
	allAccepted := true
	var firstNonAccepted string

	for i, test := range req.Tests {
		runReq.Stdin = test.Stdin
		result := runner.Run(runReq, jailDir)

		testStatus := result.Status
		if result.Status == "ok" {
			testStatus = compareOutput(result.Stdout, test.ExpectedStdout)
		}

		tests[i] = TestResponse{
			Status:       testStatus,
			Stdout:       result.Stdout,
			Stderr:       result.Stderr,
			DurationMs:   result.DurationMs,
			MemoryPeakKB: result.MemoryKB,
		}

		if testStatus != "accepted" {
			allAccepted = false
			if firstNonAccepted == "" {
				firstNonAccepted = testStatus
			}
		}

		if testStatus == "internal_error" {
			s.recordInternalError()
		}
	}

	// Determine top-level status
	topStatus := "accepted"
	if !allAccepted {
		topStatus = firstNonAccepted
	}

	resp := RunResponse{
		Status: topStatus,
		Build:  buildResp,
		Tests:  tests,
	}

	var buildMs int64
	if buildResp != nil {
		buildMs = buildResp.DurationMs
	}
	logRequest(requestID, req.Language, resp.Status, buildMs, 0, time.Since(start).Milliseconds())
	writeJSON(w, http.StatusOK, resp)
}

// HandleHealthz handles GET /healthz.
func (s *Server) HandleHealthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// HandleReadyz handles GET /readyz.
func (s *Server) HandleReadyz(w http.ResponseWriter, r *http.Request) {
	type langStatus struct {
		OK      bool   `json:"ok"`
		Version string `json:"version,omitempty"`
		Error   string `json:"error,omitempty"`
	}

	result := map[string]interface{}{}
	allOK := true

	// Check nsjail
	nsjailOK := true
	nsjailVersion := ""
	if _, err := os.Stat(runner.NsjailPath); err != nil {
		nsjailOK = false
		allOK = false
	} else {
		out, err := exec.Command(runner.NsjailPath, "--version").CombinedOutput()
		if err != nil {
			nsjailVersion = strings.TrimSpace(string(out))
			if nsjailVersion == "" {
				nsjailVersion = "available"
			}
		} else {
			nsjailVersion = strings.TrimSpace(string(out))
		}
	}
	result["nsjail"] = map[string]interface{}{
		"ok":      nsjailOK,
		"version": nsjailVersion,
	}

	// Check languages
	langs := map[string]langStatus{}
	for _, id := range s.Registry.Order {
		lang := s.Registry.Languages[id]
		cmd := lang.Run.Cmd
		if lang.Build != nil {
			cmd = lang.Build.Cmd
		}

		// Check if binary exists
		if _, err := exec.LookPath(cmd); err != nil {
			langs[id] = langStatus{OK: false, Error: fmt.Sprintf("%s not found at %s", cmd, cmd)}
			allOK = false
			continue
		}

		// Try --version
		out, _ := exec.Command(cmd, "--version").CombinedOutput()
		version := strings.TrimSpace(strings.Split(string(out), "\n")[0])
		if version == "" {
			version = "available"
		}
		langs[id] = langStatus{OK: true, Version: version}
	}
	result["languages"] = langs

	status := "ok"
	statusCode := http.StatusOK
	if !allOK {
		status = "degraded"
		statusCode = http.StatusServiceUnavailable
	}
	result["status"] = status

	writeJSON(w, statusCode, result)
}

// HandleInfo handles GET /info.
func (s *Server) HandleInfo(w http.ResponseWriter, r *http.Request) {
	// Get nsjail version
	nsjailVersion := ""
	out, _ := exec.Command(runner.NsjailPath, "--version").CombinedOutput()
	nsjailVersion = strings.TrimSpace(string(out))

	// Get disk free (simplified)
	var diskFree int64
	// Use statfs on the jail dir
	diskFree = getDiskFree(runner.JailBaseDir)

	// Build language info
	type langInfo struct {
		ID   string        `json:"id"`
		Name string        `json:"name"`
		Run  config.Limits `json:"default_run_limits"`
	}
	langs := make([]langInfo, 0, len(s.Registry.Order))
	for _, id := range s.Registry.Order {
		l := s.Registry.Languages[id]
		langs = append(langs, langInfo{ID: l.ID, Name: l.Name, Run: l.Run.Limits})
	}

	lastErr, _ := s.LastIntErrAt.Load().(string)

	resp := map[string]interface{}{
		"build_info": map[string]string{
			"version":    s.Version,
			"commit":     s.Commit,
			"go_version": s.GoVersion,
		},
		"nsjail": map[string]string{
			"path":    runner.NsjailPath,
			"version": nsjailVersion,
		},
		"languages": langs,
		"limits": map[string]interface{}{
			"max_source_bytes":   MaxSourceBytes,
			"max_tests":          MaxTests,
			"max_concurrent_jobs": s.Semaphore.MaxSlots(),
		},
		"stats": map[string]interface{}{
			"in_flight_jobs":          s.Semaphore.InFlight(),
			"jobs_total":              s.JobsTotal.Load(),
			"jobs_failed_internal":    s.JobsFailedInt.Load(),
			"last_internal_error_at":  lastErr,
			"disk_free_bytes_jail_dir": diskFree,
		},
	}

	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) recordInternalError() {
	s.JobsFailedInt.Add(1)
	s.LastIntErrAt.Store(time.Now().UTC().Format(time.RFC3339))
}

// compareOutput compares actual output with expected output.
func compareOutput(actual, expected string) string {
	if actual == expected {
		return "accepted"
	}
	// Check whitespace mismatch
	if strings.TrimSpace(actual) == strings.TrimSpace(expected) {
		return "output_whitespace_mismatch"
	}
	return "wrong_output"
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, ErrorResponse{
		Error: ErrorDetail{Code: code, Message: message},
	})
}

func logRequest(requestID, language, status string, buildMs, runMs, totalMs int64) {
	slog.Info("request_completed",
		"request_id", requestID,
		"language", language,
		"status", status,
		"build_ms", buildMs,
		"run_ms", runMs,
		"total_ms", totalMs,
		"ts", time.Now().UTC().Format(time.RFC3339),
	)
}

func getDiskFree(path string) int64 {
	// Simplified: use df command output parsing
	out, err := exec.Command("df", "-B1", path).Output()
	if err != nil {
		return 0
	}
	lines := strings.Split(string(out), "\n")
	if len(lines) < 2 {
		return 0
	}
	fields := strings.Fields(lines[1])
	if len(fields) < 4 {
		return 0
	}
	val := int64(0)
	fmt.Sscanf(fields[3], "%d", &val)
	return val
}
