// Package runner handles sandboxed code execution via nsjail.
// It manages temporary directories, source file writing, compilation,
// test execution, and cleanup.
package runner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/thesouldev/goboxd/internal/language"
	"github.com/thesouldev/goboxd/internal/models"
)

const (
	// MaxOutputBytes is the maximum bytes captured from stdout/stderr (64 KiB).
	MaxOutputBytes = 64 * 1024
)

// Runner executes code in sandboxed environments.
type Runner struct {
	nsjailPath string
}

// New creates a Runner. nsjailPath is the path to the nsjail binary.
func New(nsjailPath string) *Runner {
	return &Runner{nsjailPath: nsjailPath}
}

// Run executes a code submission against the provided test cases.
// It handles the full lifecycle: write source → compile (if needed) → run tests → cleanup.
func (r *Runner) Run(ctx context.Context, req *models.RunRequest, lang *language.Language) (*models.RunResponse, error) {
	// Create a secure temporary directory.
	tmpDir, err := os.MkdirTemp("", "goboxd-*")
	if err != nil {
		return nil, fmt.Errorf("creating temp directory: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Restrict directory permissions.
	if err := os.Chmod(tmpDir, 0700); err != nil {
		return nil, fmt.Errorf("setting temp directory permissions: %w", err)
	}

	// Determine filenames.
	sourceFilename := lang.DefaultSourceFilename
	if req.SourceFilename != "" {
		sourceFilename = req.SourceFilename
	}
	artifactFilename := lang.DefaultArtifactFilename
	if req.ArtifactFilename != "" {
		artifactFilename = req.ArtifactFilename
	}

	// Write source file.
	sourcePath := filepath.Join(tmpDir, sourceFilename)
	if err := os.WriteFile(sourcePath, []byte(req.Source), 0600); err != nil {
		return nil, fmt.Errorf("writing source file: %w", err)
	}

	resp := &models.RunResponse{}

	// Compilation step (for compiled languages).
	if lang.IsCompiled() {
		buildLimits := resolveLimits(lang.DefaultLimits, req.Build)
		compileCmd := buildCommand(lang.CompileCmd, sourceFilename, artifactFilename)

		// Append user-specified build flags.
		if req.Build != nil && len(req.Build.Flags) > 0 {
			compileCmd = append(compileCmd, req.Build.Flags...)
		}

		result, err := r.execInSandbox(ctx, tmpDir, compileCmd, "", buildLimits)
		if err != nil {
			return nil, fmt.Errorf("build execution: %w", err)
		}

		buildResult := &models.StepResult{
			Stdout: truncate(result.Stdout, MaxOutputBytes),
			Stderr: truncate(result.Stderr, MaxOutputBytes),
		}

		if result.ExitCode != 0 {
			buildResult.Status = "error"
			resp.BuildResult = buildResult
			// Build failed — mark all tests as error.
			resp.TestResults = make([]models.TestResult, len(req.Tests))
			for i := range req.Tests {
				resp.TestResults[i] = models.TestResult{
					Status:         "error",
					Stderr:         "build failed",
					ExpectedStdout: req.Tests[i].ExpectedStdout,
				}
			}
			return resp, nil
		}
		buildResult.Status = "success"
		resp.BuildResult = buildResult
	}

	// Run each test case.
	runLimits := resolveLimits(lang.DefaultLimits, req.Run)
	runCmd := buildCommand(lang.RunCmd, sourceFilename, artifactFilename)

	// Append user-specified run flags.
	if req.Run != nil && len(req.Run.Flags) > 0 {
		runCmd = append(runCmd, req.Run.Flags...)
	}

	resp.TestResults = make([]models.TestResult, len(req.Tests))
	for i, tc := range req.Tests {
		result, err := r.execInSandbox(ctx, tmpDir, runCmd, tc.Stdin, runLimits)
		if err != nil {
			resp.TestResults[i] = models.TestResult{
				Status: "error",
				Stderr: err.Error(),
			}
			continue
		}

		stdout := truncate(result.Stdout, MaxOutputBytes)
		stderr := truncate(result.Stderr, MaxOutputBytes)

		resp.TestResults[i] = models.TestResult{
			Stdout:         stdout,
			Stderr:         stderr,
			ExpectedStdout: tc.ExpectedStdout,
		}

		if result.ExitCode != 0 {
			resp.TestResults[i].Status = "error"
		} else if strings.TrimRight(stdout, "\n") == strings.TrimRight(tc.ExpectedStdout, "\n") {
			resp.TestResults[i].Status = "pass"
		} else {
			resp.TestResults[i].Status = "fail"
		}
	}

	return resp, nil
}

// buildCommand replaces template placeholders in a command template.
func buildCommand(template []string, sourceFilename, artifactFilename string) []string {
	cmd := make([]string, len(template))
	for i, part := range template {
		s := strings.ReplaceAll(part, "{source}", sourceFilename)
		s = strings.ReplaceAll(s, "{artifact}", artifactFilename)
		cmd[i] = s
	}
	return cmd
}

// resolveLimits merges per-request limits over language defaults.
func resolveLimits(defaults language.Limits, opts *models.StepOpts) language.Limits {
	result := defaults
	if opts == nil || opts.Limits == nil {
		return result
	}
	if opts.Limits.WallTimeS != nil {
		result.WallTimeS = *opts.Limits.WallTimeS
	}
	if opts.Limits.MemoryKB != nil {
		result.MemoryKB = *opts.Limits.MemoryKB
	}
	if opts.Limits.MaxProcesses != nil {
		result.MaxProcesses = *opts.Limits.MaxProcesses
	}
	return result
}

// truncate limits a string to maxBytes, appending a truncation notice if needed.
func truncate(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	return s[:maxBytes] + "\n... [truncated]"
}

// execResult holds the output of a sandboxed execution.
type execResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// execInSandbox runs a command inside nsjail with the given limits.
func (r *Runner) execInSandbox(ctx context.Context, workDir string, cmd []string, stdin string, limits language.Limits) (*execResult, error) {
	args := buildNsjailArgs(r.nsjailPath, workDir, cmd, limits)
	return executeProcess(ctx, args, workDir, stdin, limits)
}

// stdinReader creates a bytes.Reader from a string for use as process stdin.
func stdinReader(s string) *bytes.Reader {
	return bytes.NewReader([]byte(s))
}
