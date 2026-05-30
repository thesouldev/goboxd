// Package runner orchestrates the build → run → compare loop for a single
// POST /run request.
package runner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/thesouldev/goboxd/internal/config"
	"github.com/thesouldev/goboxd/internal/sandbox"
)

// Status values for build and test results.
const (
	StatusOK                    = "ok"
	StatusFailed                = "failed"
	StatusInternalError         = "internal_error"
	StatusAccepted              = "accepted"
	StatusWrongOutput           = "wrong_output"
	StatusWhitespaceMismatch    = "output_whitespace_mismatch"
	StatusTimeExceeded          = "time_exceeded"
	StatusMemoryExceeded        = "memory_exceeded"
	StatusRuntimeError          = "runtime_error"
	StatusNotExecuted           = "not_executed"
	StatusBuildFailed           = "build_failed"
)

// BuildResult is the result of the optional build step.
type BuildResult struct {
	Status     string `json:"status"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	DurationMS int64  `json:"duration_ms"`
}

// TestResult is the result of one test case.
type TestResult struct {
	Status       string `json:"status"`
	Stdout       string `json:"stdout"`
	Stderr       string `json:"stderr"`
	DurationMS   int64  `json:"duration_ms"`
	MemoryPeakKB int64  `json:"memory_peak_kb"`
}

// RunResult is the top-level result of a POST /run request.
type RunResult struct {
	Status string       `json:"status"`
	Build  *BuildResult `json:"build,omitempty"`
	Tests  []TestResult `json:"tests"`
}

// TestCase is one entry from the request.
type TestCase struct {
	Stdin          string `json:"stdin"`
	ExpectedStdout string `json:"expected_stdout"`
}

// Request is the validated, parsed POST /run body.
type Request struct {
	Language         *config.Language
	Source           []byte
	SourceFilename   string
	ArtifactFilename string
	BuildFlags       []string
	RunFlags         []string
	BuildLimits      config.Limits
	RunLimits        config.Limits
	Tests            []TestCase
	NsjailPath       string
	JailDir          string
	StdoutLimit      int64
	StderrLimit      int64
}

// Execute runs the full build+test cycle for req.
// It creates a fresh scratch dir, runs the build if needed, runs each test,
// and always cleans up the scratch dir — even on panic.
// Security fix #5: os.MkdirTemp ensures a unique, never-reused directory.
// Security fix #7: defer os.RemoveAll is panic-safe.
func Execute(ctx context.Context, req Request) RunResult {
	// --- create unique scratch directory ---
	// Security fix #5: use os.MkdirTemp — unique per request, no UID collision.
	// Security fix #2: use the stdlib API, never exec.Command("mkdir ...")
	scratchDir, err := os.MkdirTemp(req.JailDir, "job-")
	if err != nil {
		return internalError(fmt.Sprintf("create scratch dir: %v", err), len(req.Tests))
	}
	// Security fix #7: defer ensures cleanup on every exit path including panic.
	defer func() {
		if err := os.RemoveAll(scratchDir); err != nil {
			// Log but don't fail — the response is already determined.
			fmt.Fprintf(os.Stderr, "[runner] cleanup failed for %s: %v\n", scratchDir, err)
		}
	}()

	lang := req.Language

	// --- write source file ---
	// Security fix #1: use sandbox.ResolvePath to prevent path traversal.
	srcPath, err := sandbox.ResolvePath(scratchDir, req.SourceFilename)
	if err != nil {
		return internalError(fmt.Sprintf("resolve source path: %v", err), len(req.Tests))
	}
	// Security fix #2: os.WriteFile, not exec.Command("cp ...")
	if err := os.WriteFile(srcPath, req.Source, 0o644); err != nil {
		return internalError(fmt.Sprintf("write source: %v", err), len(req.Tests))
	}

	result := RunResult{}

	// --- build step (compiled languages only) ---
	if lang.Build != nil {
		buildResult, ok := runBuild(ctx, req, lang, scratchDir, srcPath)
		result.Build = &buildResult
		if !ok {
			result.Status = StatusBuildFailed
			result.Tests = notExecuted(len(req.Tests))
			return result
		}
	}

	// --- run each test ---
	result.Tests = make([]TestResult, len(req.Tests))
	for i, tc := range req.Tests {
		result.Tests[i] = runTest(ctx, req, lang, scratchDir, srcPath, tc)
	}

	result.Status = topLevelStatus(result.Build, result.Tests)
	return result
}

// runBuild executes the build step and returns (BuildResult, success).
func runBuild(ctx context.Context, req Request, lang *config.Language, scratchDir, srcPath string) (BuildResult, bool) {
	artPath := filepath.Join(scratchDir, req.ArtifactFilename)

	expandedArgs := sandbox.ExpandArgs(
		lang.Build.Args,
		filepath.Base(srcPath),
		filepath.Base(artPath),
		req.BuildFlags,
	)

	limits := sandbox.MergeWithCap(lang.Build.Limits, req.BuildLimits)

	start := time.Now()
	res, err := sandbox.Run(ctx, sandbox.RunConfig{
		NsjailPath:  req.NsjailPath,
		JailDir:     req.JailDir,
		WorkDir:     scratchDir,
		Cmd:         lang.Build.Cmd,
		Args:        expandedArgs,
		Limits:      limits,
		StdoutLimit: req.StdoutLimit,
		StderrLimit: req.StderrLimit,
	})
	dur := time.Since(start).Milliseconds()

	br := BuildResult{
		Stdout:     string(res.Stdout),
		Stderr:     string(res.Stderr),
		DurationMS: dur,
	}

	if err != nil {
		br.Status = StatusInternalError
		return br, false
	}
	if res.ExitCode != 0 || res.TimedOut {
		br.Status = StatusFailed
		return br, false
	}
	br.Status = StatusOK
	return br, true
}

// runTest executes one test case and returns its result.
func runTest(ctx context.Context, req Request, lang *config.Language, scratchDir, srcPath string, tc TestCase) TestResult {
	var runCmd string
	var runArgs []string

	if lang.Build != nil {
		// Compiled: run the artifact.
		artPath := filepath.Join(scratchDir, req.ArtifactFilename)
		runCmd = lang.Run.Cmd
		// Replace {{artifact}} placeholder in run cmd itself if present.
		runCmd = strings.ReplaceAll(runCmd, "{{artifact}}", filepath.Base(artPath))
		runArgs = sandbox.ExpandArgs(lang.Run.Args, filepath.Base(srcPath), filepath.Base(artPath), req.RunFlags)
	} else {
		// Interpreted: run the source directly.
		runCmd = lang.Run.Cmd
		runArgs = sandbox.ExpandArgs(lang.Run.Args, filepath.Base(srcPath), "", req.RunFlags)
	}

	limits := sandbox.MergeWithCap(lang.Run.Limits, req.RunLimits)

	res, err := sandbox.Run(ctx, sandbox.RunConfig{
		NsjailPath:  req.NsjailPath,
		JailDir:     req.JailDir,
		WorkDir:     scratchDir,
		Cmd:         runCmd,
		Args:        runArgs,
		Stdin:       []byte(tc.Stdin),
		Limits:      limits,
		StdoutLimit: req.StdoutLimit,
		StderrLimit: req.StderrLimit,
	})

	tr := TestResult{
		Stdout:     string(res.Stdout),
		Stderr:     string(res.Stderr),
		DurationMS: res.DurationMS,
	}

	if err != nil {
		tr.Status = StatusInternalError
		return tr
	}

	tr.Status = classify(res, tc.ExpectedStdout)
	return tr
}

// classify maps a sandbox.Result to a test status string.
func classify(res sandbox.Result, expected string) string {
	if res.TimedOut {
		return StatusTimeExceeded
	}
	if res.OOM {
		return StatusMemoryExceeded
	}
	if res.ExitCode != 0 {
		return StatusRuntimeError
	}
	got := string(res.Stdout)
	if got == expected {
		return StatusAccepted
	}
	if normalizeWhitespace(got) == normalizeWhitespace(expected) {
		return StatusWhitespaceMismatch
	}
	return StatusWrongOutput
}

// normalizeWhitespace collapses all whitespace runs to a single space and trims.
func normalizeWhitespace(s string) string {
	var b strings.Builder
	inSpace := false
	for _, r := range strings.TrimSpace(s) {
		if unicode.IsSpace(r) {
			if !inSpace {
				b.WriteRune(' ')
				inSpace = true
			}
		} else {
			b.WriteRune(r)
			inSpace = false
		}
	}
	return b.String()
}

// topLevelStatus computes the top-level status from build + test results.
func topLevelStatus(build *BuildResult, tests []TestResult) string {
	if build != nil && build.Status == StatusFailed {
		return StatusBuildFailed
	}
	if build != nil && build.Status == StatusInternalError {
		return StatusInternalError
	}
	for _, t := range tests {
		if t.Status != StatusAccepted {
			return t.Status
		}
	}
	return StatusAccepted
}

// notExecuted returns a slice of not_executed test results.
func notExecuted(n int) []TestResult {
	out := make([]TestResult, n)
	for i := range out {
		out[i] = TestResult{Status: StatusNotExecuted}
	}
	return out
}

// internalError builds a RunResult for sandbox setup failures.
func internalError(msg string, nTests int) RunResult {
	_ = msg // logged by caller
	return RunResult{
		Status: StatusInternalError,
		Tests:  notExecuted(nTests),
	}
}

