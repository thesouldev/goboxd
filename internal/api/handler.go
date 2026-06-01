package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/thesouldev/goboxd/internal/config"
	"github.com/thesouldev/goboxd/internal/executor"
	"github.com/thesouldev/goboxd/internal/stats"
)

const (
	defaultMaxBodyBytes   = 512 * 1024
	defaultMaxSourceBytes = 256 * 1024
	defaultMaxTests       = 50
	defaultMaxIOBytes     = 64 * 1024
)

var filenamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

type Handler struct {
	Registry       *config.Registry
	Index          map[string]config.Language
	Executor       *executor.Executor
	Stats          *stats.Stats
	MaxSourceBytes int
	MaxTests       int
	MaxIOBytes     int
	BuildInfo      BuildInfo
	Concurrency    int
}

type BuildInfo struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	GoVersion string `json:"go_version"`
}

type RunRequest struct {
	Language         string             `json:"language"`
	Source           string             `json:"source"`
	SourceFilename   string             `json:"source_filename"`
	ArtifactFilename string             `json:"artifact_filename"`
	Build            *BuildRequest      `json:"build"`
	Run              *RunRequestOptions `json:"run"`
	Tests            []TestCaseRequest  `json:"tests"`
}

type BuildRequest struct {
	Limits *LimitsRequest `json:"limits"`
	Flags  []string       `json:"flags"`
}

type RunRequestOptions struct {
	Limits *LimitsRequest `json:"limits"`
	Flags  []string       `json:"flags"`
}

type LimitsRequest struct {
	WallTimeS    int `json:"wall_time_s"`
	MemoryKB     int `json:"memory_kb"`
	MaxProcesses int `json:"max_processes"`
}

type TestCaseRequest struct {
	Stdin          string `json:"stdin"`
	ExpectedStdout string `json:"expected_stdout"`
}

type RunResponse struct {
	Status string         `json:"status"`
	Build  BuildResponse  `json:"build"`
	Tests  []TestResponse `json:"tests"`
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

type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func NewHandler(reg *config.Registry, exec *executor.Executor, stats *stats.Stats, build BuildInfo, concurrency int) *Handler {
	idx := make(map[string]config.Language, len(reg.Languages))
	for _, lang := range reg.Languages {
		idx[lang.ID] = lang
	}
	return &Handler{
		Registry:       reg,
		Index:          idx,
		Executor:       exec,
		Stats:          stats,
		MaxSourceBytes: defaultMaxSourceBytes,
		MaxTests:       defaultMaxTests,
		MaxIOBytes:     defaultMaxIOBytes,
		BuildInfo:      build,
		Concurrency:    concurrency,
	}
}

func (h *Handler) Run(w http.ResponseWriter, r *http.Request) {
	h.Stats.IncTotal()
	h.Stats.IncInFlight()
	defer h.Stats.DecInFlight()

	var req RunRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid_json", "unexpected trailing data")
		return
	}

	lang, ok := h.Index[req.Language]
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown_language", "language not registered")
		return
	}
	setLanguage(w, req.Language)

	if len(req.Source) == 0 {
		writeError(w, http.StatusBadRequest, "invalid_request", "source is required")
		return
	}
	if len(req.Source) > h.MaxSourceBytes {
		writeError(w, http.StatusBadRequest, "limit_exceeded", "source exceeds max size")
		return
	}
	if len(req.Tests) > h.MaxTests {
		writeError(w, http.StatusBadRequest, "limit_exceeded", "too many tests")
		return
	}
	for i := range req.Tests {
		if len(req.Tests[i].Stdin) > h.MaxIOBytes {
			writeError(w, http.StatusBadRequest, "limit_exceeded", "stdin exceeds max size")
			return
		}
		if len(req.Tests[i].ExpectedStdout) > h.MaxIOBytes {
			writeError(w, http.StatusBadRequest, "limit_exceeded", "expected_stdout exceeds max size")
			return
		}
	}

	sourceFilename, artifactFilename, err := resolveFilenames(lang, req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_filename", err.Error())
		return
	}

	buildFlags := []string{}
	runFlags := []string{}
	var buildLimits *config.Limits
	var runLimits *config.Limits

	if req.Build != nil {
		if lang.Build == nil {
			writeError(w, http.StatusBadRequest, "invalid_request", "build is not supported for this language")
			return
		}
		if ok, bad := flagsAllowed(req.Build.Flags, lang.Build); !ok {
			writeError(w, http.StatusBadRequest, "disallowed_flag", "flag '"+bad+"' is not in the allowlist")
			return
		}
		buildFlags = req.Build.Flags
		if req.Build.Limits != nil {
			buildLimits = toLimits(req.Build.Limits)
		}
	}

	if req.Run != nil {
		if ok, bad := flagsAllowed(req.Run.Flags, &lang.Run); !ok {
			writeError(w, http.StatusBadRequest, "disallowed_flag", "flag '"+bad+"' is not in the allowlist")
			return
		}
		runFlags = req.Run.Flags
		if req.Run.Limits != nil {
			runLimits = toLimits(req.Run.Limits)
		}
	}

	ctx := r.Context()
	result, err := h.Executor.Run(ctx, executor.ExecRequest{
		Language:         lang,
		Source:           req.Source,
		SourceFilename:   sourceFilename,
		ArtifactFilename: artifactFilename,
		BuildFlags:       buildFlags,
		RunFlags:         runFlags,
		BuildLimits:      buildLimits,
		RunLimits:        runLimits,
		Tests:            toTestCases(req.Tests),
	})
	if err != nil {
		h.Stats.IncFailed()
		writeError(w, http.StatusInternalServerError, "internal_error", "execution failed")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Wall-Time-Ms", formatInt(result.WallTimeMs))
	w.Header().Set("X-CPU-Time-Ms", formatInt(result.CPUTimeMs))

	resp := RunResponse{
		Status: result.Status,
		Build: BuildResponse{
			Status:     result.Build.Status,
			Stdout:     result.Build.Stdout,
			Stderr:     result.Build.Stderr,
			DurationMs: result.Build.DurationMs,
		},
		Tests: make([]TestResponse, 0, len(result.Tests)),
	}

	for _, t := range result.Tests {
		resp.Tests = append(resp.Tests, TestResponse{
			Status:       t.Status,
			Stdout:       t.Stdout,
			Stderr:       t.Stderr,
			DurationMs:   t.DurationMs,
			MemoryPeakKB: t.MemoryPeakKB,
		})
	}

	_ = json.NewEncoder(w).Encode(resp)
}

func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Readyz(w http.ResponseWriter, r *http.Request) {
	status := http.StatusOK
	resp := map[string]any{
		"status": "ok",
	}

	nsjailInfo := map[string]any{"ok": true}
	if nsjailPath, err := exec.LookPath("nsjail"); err != nil {
		nsjailInfo["ok"] = false
		nsjailInfo["error"] = err.Error()
		status = http.StatusServiceUnavailable
	} else {
		version, _ := probeVersionArgs(nsjailPath, []string{"--version"})
		nsjailInfo["version"] = version
		if err := smokeJail(); err != nil {
			nsjailInfo["ok"] = false
			nsjailInfo["error"] = err.Error()
			status = http.StatusServiceUnavailable
		}
	}
	resp["nsjail"] = nsjailInfo

	langs := map[string]any{}
	for _, lang := range h.Registry.Languages {
		info := map[string]any{"ok": true}
		if err := checkCommand(lang.Run.Cmd); err != nil {
			info["ok"] = false
			info["error"] = err.Error()
			status = http.StatusServiceUnavailable
		}
		if lang.Build != nil {
			if err := checkCommand(lang.Build.Cmd); err != nil {
				info["ok"] = false
				info["error"] = err.Error()
				status = http.StatusServiceUnavailable
			}
		}
		if ver, err := probeLanguageVersion(lang); err == nil && ver != "" {
			info["version"] = ver
		}
		langs[lang.ID] = info
	}
	resp["languages"] = langs

	if status != http.StatusOK {
		resp["status"] = "error"
	}
	writeJSON(w, status, resp)
}

func (h *Handler) Info(w http.ResponseWriter, r *http.Request) {
	inFlight, total, failed := h.Stats.Snapshot()
	jailDir := os.TempDir()
	freeBytes, _ := diskFreeBytes(jailDir)
	nsjailPath, _ := exec.LookPath("nsjail")
	nsjailVer, _ := probeVersionArgs("nsjail", []string{"--version"})

	resp := map[string]any{
		"build_info": h.BuildInfo,
		"nsjail": map[string]any{
			"path":    nsjailPath,
			"version": nsjailVer,
		},
		"languages": h.Registry.Languages,
		"limits": map[string]any{
			"max_source_bytes":    h.MaxSourceBytes,
			"max_tests":           h.MaxTests,
			"max_concurrent_jobs": h.Concurrency,
		},
		"stats": map[string]any{
			"in_flight_jobs":           inFlight,
			"jobs_total":               total,
			"jobs_failed_internal":     failed,
			"disk_free_bytes_jail_dir": freeBytes,
		},
	}

	writeJSON(w, http.StatusOK, resp)
}

func resolveFilenames(lang config.Language, req RunRequest) (string, string, error) {
	source := lang.SourceFilename
	artifact := lang.ArtifactFilename

	if lang.SourceFilenameStrategy == config.FilenameFromRequest {
		source = req.SourceFilename
	}
	if lang.ArtifactFilenameStrategy == config.FilenameFromRequest {
		artifact = req.ArtifactFilename
	}

	if source == "" {
		return "", "", errors.New("source_filename is required")
	}
	if err := validateFilename(source); err != nil {
		return "", "", err
	}
	if artifact != "" {
		if err := validateFilename(artifact); err != nil {
			return "", "", err
		}
	}
	return source, artifact, nil
}

func validateFilename(name string) error {
	if name == "" {
		return errors.New("filename is empty")
	}
	if strings.Contains(name, "..") || strings.Contains(name, "/") || strings.Contains(name, "\\") || strings.ContainsRune(name, '\x00') {
		return errors.New("filename contains invalid characters")
	}
	if !filenamePattern.MatchString(name) {
		return errors.New("filename does not match allowed pattern")
	}
	return nil
}

func flagsAllowed(flags []string, cmd *config.Command) (bool, string) {
	if cmd == nil {
		if len(flags) > 0 {
			return false, flags[0]
		}
		return true, ""
	}
	if len(flags) == 0 {
		return true, ""
	}
	allowlist := cmd.FlagAllowlist
	for _, flag := range flags {
		if !flagAllowed(flag, allowlist) {
			return false, flag
		}
	}
	return true, ""
}

func flagAllowed(flag string, allowlist []string) bool {
	for _, allowed := range allowlist {
		if allowed == flag {
			return true
		}
		if strings.ContainsAny(allowed, "*?[") {
			if ok, _ := path.Match(allowed, flag); ok {
				return true
			}
		}
	}
	return false
}

func toLimits(req *LimitsRequest) *config.Limits {
	if req == nil {
		return nil
	}
	return &config.Limits{
		WallTimeS:    req.WallTimeS,
		MemoryKB:     req.MemoryKB,
		MaxProcesses: req.MaxProcesses,
	}
}

func toTestCases(in []TestCaseRequest) []executor.TestCase {
	out := make([]executor.TestCase, 0, len(in))
	for _, tc := range in {
		out = append(out, executor.TestCase{Stdin: tc.Stdin, ExpectedStdout: tc.ExpectedStdout})
	}
	return out
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{Error: errorBody{Code: code, Message: message}})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func checkCommand(cmd string) error {
	if strings.Contains(cmd, "{{") {
		return nil
	}
	if strings.HasPrefix(cmd, "./") {
		return nil
	}
	if filepath.IsAbs(cmd) {
		_, err := exec.LookPath(cmd)
		return err
	}
	_, err := exec.LookPath(cmd)
	return err
}

func probeVersionArgs(cmd string, args []string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, cmd, args...).CombinedOutput()
	if err != nil {
		return "unknown", err
	}
	return strings.TrimSpace(string(out)), nil
}

func probeLanguageVersion(lang config.Language) (string, error) {
	cmd := lang.Run.Cmd
	if strings.Contains(cmd, "{{") || strings.HasPrefix(cmd, "./") {
		return "", nil
	}
	return probeVersionArgs(cmd, versionArgsFor(cmd))
}

func versionArgsFor(cmd string) []string {
	switch {
	case strings.Contains(cmd, "javac"):
		return []string{"-version"}
	case strings.Contains(cmd, "java"):
		return []string{"-version"}
	case strings.Contains(cmd, "iverilog"):
		return []string{"-V"}
	default:
		return []string{"--version"}
	}
}

func smokeJail() error {
	ws, err := executor.NewWorkspace(100000, 100000)
	if err != nil {
		return err
	}
	defer ws.Close()

	res, err := executor.RunInJail(ws.Dir, "/bin/true", []string{}, config.Limits{
		WallTimeS:    1,
		MemoryKB:     16384,
		MaxProcesses: 8,
	}, 100000, 100000, nil)
	if err != nil {
		return err
	}
	if res.ExitCode != 0 {
		detail := strings.TrimSpace(res.Stderr + "\n" + res.Log)
		if detail == "" {
			detail = "nsjail smoke test failed"
		}
		return errors.New(detail)
	}
	return nil
}

func DefaultMaxBodyBytes() int64 {
	return defaultMaxBodyBytes
}
