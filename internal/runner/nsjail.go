package runner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/thesouldev/goboxd/internal/language"
)

// buildNsjailArgs constructs the nsjail command line arguments.
// Commands are passed as argument slices — never concatenated into a shell
// string — to prevent command injection.
func buildNsjailArgs(nsjailPath, workDir string, cmd []string, limits language.Limits) []string {
	args := []string{
		nsjailPath,
		"--mode", "o",
		"--chroot", "/",
		"--cwd", workDir,
		// Resource limits
		"--time_limit", fmt.Sprintf("%d", limits.WallTimeS),
		"--rlimit_as", fmt.Sprintf("%d", limits.MemoryKB/1024), // nsjail expects MiB for rlimit_as
		"--max_cpus", "1",
		// Filesystem: bind-mount the work directory read-write
		"--bindmount", fmt.Sprintf("%s:%s", workDir, workDir),
		// Silence nsjail's own logging
		"--really_quiet",
		"--disable_clone_newnet", // needed for some setups
		// Environment
		"--env", "PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
		"--env", "HOME=" + workDir,
	}

	if cgroupsSupported() {
		args = append(args, "--cgroup_pids_max", fmt.Sprintf("%d", limits.MaxProcesses))
	} else {
		// Fallback for macOS Docker Desktop where cgroups may not be available inside the container.
		args = append(args, "--disable_clone_newcgroup")
	}

	args = append(args, "--") // Separator between nsjail args and the sandboxed command
	args = append(args, cmd...)
	return args
}

// cgroupsSupported checks if the cgroup filesystem is available and should be used.
func cgroupsSupported() bool {
	if os.Getenv("GOBOXD_DISABLE_CGROUPS") == "1" {
		return false
	}
	_, err := os.Stat("/sys/fs/cgroup")
	return err == nil
}

// executeProcess runs a command with the given arguments, captures output,
// and enforces a timeout via context.
func executeProcess(ctx context.Context, args []string, workDir, stdin string, limits language.Limits) (*execResult, error) {
	// Create a context with a timeout slightly beyond the nsjail time limit
	// to allow nsjail to enforce its own limit first.
	timeout := time.Duration(limits.WallTimeS+2) * time.Second
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	//nolint:gosec // args are built from validated config, not user input
	proc := exec.CommandContext(ctx, args[0], args[1:]...)
	proc.Dir = workDir

	// Set stdin.
	if stdin != "" {
		proc.Stdin = bytes.NewReader([]byte(stdin))
	}

	// Capture stdout and stderr with size limits.
	var stdoutBuf, stderrBuf limitedBuffer
	stdoutBuf.maxBytes = MaxOutputBytes + 1 // +1 to detect truncation
	stderrBuf.maxBytes = MaxOutputBytes + 1
	proc.Stdout = &stdoutBuf
	proc.Stderr = &stderrBuf

	start := time.Now()
	err := proc.Run()
	durationMs := time.Since(start).Milliseconds()

	result := &execResult{
		Stdout:     stdoutBuf.String(),
		Stderr:     stderrBuf.String(),
		DurationMs: durationMs,
	}

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			result.ExitCode = -1
			result.Stderr = appendLine(result.Stderr, "execution timed out")
			return result, nil
		}
		if exitErr, ok := err.(*exec.ExitError); ok {
			if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				result.ExitCode = status.ExitStatus()
			} else {
				result.ExitCode = 1
			}
			return result, nil
		}
		return nil, fmt.Errorf("execution failed: %w", err)
	}

	result.ExitCode = 0
	return result, nil
}


// limitedBuffer is a bytes.Buffer that stops accepting writes after maxBytes.
type limitedBuffer struct {
	buf      bytes.Buffer
	maxBytes int
}

func (lb *limitedBuffer) Write(p []byte) (int, error) {
	remaining := lb.maxBytes - lb.buf.Len()
	if remaining <= 0 {
		return len(p), nil // silently discard
	}
	if len(p) > remaining {
		p = p[:remaining]
	}
	return lb.buf.Write(p)
}

func (lb *limitedBuffer) String() string {
	return lb.buf.String()
}

// appendLine appends a line to a string, adding a newline separator if needed.
func appendLine(s, line string) string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return line
	}
	return s + "\n" + line
}
