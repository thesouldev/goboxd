package runner

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/goboxd/internal/config"
)

const (
	// MaxOutputBytes is the maximum bytes read from stdout/stderr (4 MiB).
	// HOLE 6: Unbounded child output prevention.
	MaxOutputBytes = 4 * 1024 * 1024
	// TruncationMarker is appended when output is truncated.
	TruncationMarker = "[...output truncated]"
)

var jailCounter atomic.Int64

// JailBaseDir is the base directory for jail workspaces.
var JailBaseDir = "/tmp/goboxd_jails"

// NsjailPath is the path to the nsjail binary.
var NsjailPath = "/usr/bin/nsjail"

// RunRequest represents a single test execution request.
type RunRequest struct {
	Language         *config.Language
	Source           string
	SourceFilename   string
	ArtifactFilename string
	BuildFlags       []string
	BuildLimits      *config.Limits
	RunLimits        *config.Limits
	Stdin            string
}

// RunResult holds the result of a single execution.
type RunResult struct {
	Status     string
	Stdout     string
	Stderr     string
	DurationMs int64
	MemoryKB   int64
}

// BuildResult holds the result of a build step.
type BuildResult struct {
	Status     string
	Stdout     string
	Stderr     string
	DurationMs int64
}

// MakeJailDir creates a unique jail directory.
// HOLE 5: UID collision prevention using atomic counter + PID + random suffix.
func MakeJailDir() (string, error) {
	suffix := make([]byte, 4)
	if _, err := rand.Read(suffix); err != nil {
		return "", fmt.Errorf("generate random suffix: %w", err)
	}
	dirName := fmt.Sprintf("jail_%d_%d_%s",
		jailCounter.Add(1),
		os.Getpid(),
		hex.EncodeToString(suffix),
	)
	dir := filepath.Join(JailBaseDir, dirName)
	// HOLE 2: Use os.MkdirAll directly, no shell commands.
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("create jail dir: %w", err)
	}
	return dir, nil
}

// CleanupStaleJails removes jail directories older than 10 minutes.
// HOLE 7: Stale jail directory cleanup.
func CleanupStaleJails() {
	entries, err := os.ReadDir(JailBaseDir)
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-10 * time.Minute)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			// HOLE 2: Use os.RemoveAll directly, no shell commands.
			os.RemoveAll(filepath.Join(JailBaseDir, entry.Name()))
		}
	}
}

// Build compiles source code using nsjail.
func Build(req *RunRequest, jailDir string) *BuildResult {
	lang := req.Language
	if lang.Build == nil {
		return &BuildResult{Status: "ok", DurationMs: 0}
	}

	limits := lang.Build.Limits
	if req.BuildLimits != nil {
		limits = *req.BuildLimits
	}

	// Write source file
	srcPath := filepath.Join(jailDir, req.SourceFilename)
	if err := os.WriteFile(srcPath, []byte(req.Source), 0644); err != nil {
		return &BuildResult{Status: "internal_error", Stderr: err.Error()}
	}

	// Build args with template substitution
	args := buildNsjailArgs(jailDir, lang.Build, req, limits, true)

	start := time.Now()
	stdout, stderr, err := execNsjail(args, "", limits.WallTimeS)
	duration := time.Since(start).Milliseconds()

	if err != nil {
		status := "failed"
		if isInternalError(err) {
			status = "internal_error"
		}
		return &BuildResult{Status: status, Stdout: stdout, Stderr: stderr, DurationMs: duration}
	}

	return &BuildResult{Status: "ok", Stdout: stdout, Stderr: stderr, DurationMs: duration}
}

// Run executes compiled/interpreted code using nsjail.
func Run(req *RunRequest, jailDir string) *RunResult {
	lang := req.Language

	limits := lang.Run.Limits
	if req.RunLimits != nil {
		limits = *req.RunLimits
	}

	// For interpreted languages, write source if not already written (no build step)
	if lang.Build == nil {
		srcPath := filepath.Join(jailDir, req.SourceFilename)
		if _, err := os.Stat(srcPath); os.IsNotExist(err) {
			if err := os.WriteFile(srcPath, []byte(req.Source), 0644); err != nil {
				return &RunResult{Status: "internal_error", Stderr: err.Error()}
			}
		}
	}

	args := buildNsjailArgs(jailDir, &lang.Run, req, limits, false)

	start := time.Now()
	stdout, stderr, err := execNsjail(args, req.Stdin, limits.WallTimeS)
	duration := time.Since(start).Milliseconds()

	if err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if ok {
			code := exitErr.ExitCode()
			// nsjail uses exit code 109 for time limit
			if code == 109 {
				return &RunResult{Status: "time_exceeded", Stdout: stdout, Stderr: stderr, DurationMs: duration}
			}
			// Exit code from nsjail indicating OOM
			if code == 2 || strings.Contains(stderr, "memory") {
				return &RunResult{Status: "memory_exceeded", Stdout: stdout, Stderr: stderr, DurationMs: duration}
			}
			return &RunResult{Status: "runtime_error", Stdout: stdout, Stderr: stderr, DurationMs: duration}
		}
		if isInternalError(err) {
			return &RunResult{Status: "internal_error", Stdout: stdout, Stderr: stderr, DurationMs: duration}
		}
		return &RunResult{Status: "runtime_error", Stdout: stdout, Stderr: stderr, DurationMs: duration}
	}

	return &RunResult{Status: "ok", Stdout: stdout, Stderr: stderr, DurationMs: duration}
}

func buildNsjailArgs(jailDir string, step *config.Step, req *RunRequest, limits config.Limits, isBuild bool) []string {
	// nsjail rlimit_as is in MB, convert from KB
	memoryMB := limits.MemoryKB / 1024

	args := []string{
		NsjailPath,
		"--mode", "o",
		"--chroot", jailDir,
		"--time_limit", strconv.Itoa(limits.WallTimeS),
		"--rlimit_as", strconv.Itoa(memoryMB),
		"--max_cpus", "1",
		"--rlimit_nproc", strconv.Itoa(limits.MaxProcesses),
		"--rlimit_fsize", "64", // 64 MiB max file size
		"--cwd", "/",
		"--disable_proc",
		"--really_quiet",
		"--",
	}

	// Resolve the command (may contain template vars like ./{{artifact}})
	cmd := substituteArg(step.Cmd, req, jailDir, isBuild)
	args = append(args, cmd)

	// Substitute template variables in step args
	for _, arg := range step.Args {
		if arg == "{{flags}}" {
			// Expand flags inline
			if isBuild && len(req.BuildFlags) > 0 {
				args = append(args, req.BuildFlags...)
			}
			continue
		}
		resolved := substituteArg(arg, req, jailDir, isBuild)
		args = append(args, resolved)
	}

	return args
}

func substituteArg(arg string, req *RunRequest, _ string, _ bool) string {
	arg = strings.ReplaceAll(arg, "{{source}}", req.SourceFilename)
	artifact := req.ArtifactFilename
	if artifact == "" && req.Language.Artifact != "" {
		artifact = req.Language.Artifact
	}
	arg = strings.ReplaceAll(arg, "{{artifact}}", artifact)
	return arg
}

func execNsjail(args []string, stdin string, _ int) (string, string, error) {
	cmd := exec.Command(args[0], args[1:]...)

	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}

	// HOLE 6: Use LimitReader to prevent unbounded output.
	var stdoutBuf, stderrBuf bytes.Buffer
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return "", "", fmt.Errorf("stdout pipe: %w", err)
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return "", "", fmt.Errorf("stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return "", "", err
	}

	// Read with limits
	stdoutLimited := io.LimitReader(stdoutPipe, MaxOutputBytes)
	stderrLimited := io.LimitReader(stderrPipe, MaxOutputBytes)

	io.Copy(&stdoutBuf, stdoutLimited)
	io.Copy(&stderrBuf, stderrLimited)

	err = cmd.Wait()

	stdout := stdoutBuf.String()
	stderr := stderrBuf.String()

	if stdoutBuf.Len() >= MaxOutputBytes {
		stdout += TruncationMarker
	}
	if stderrBuf.Len() >= MaxOutputBytes {
		stderr += TruncationMarker
	}

	return stdout, stderr, err
}

func isInternalError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "no such file") ||
		strings.Contains(msg, "permission denied") ||
		strings.Contains(msg, "executable file not found")
}
