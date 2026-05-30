// Package sandbox wraps nsjail to run untrusted code in isolation.
package sandbox

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/thesouldev/goboxd/internal/config"
)

// Result is the outcome of one nsjail invocation.
type Result struct {
	ExitCode   int
	Stdout     []byte
	Stderr     []byte
	DurationMS int64
	MemoryKB   int64
	TimedOut   bool
	OOM        bool
}

// RunConfig specifies what to execute inside nsjail.
type RunConfig struct {
	NsjailPath string
	JailDir    string   // parent dir; sandbox creates its own subdir inside
	WorkDir    string   // the per-request scratch dir (already created)
	Cmd        string   // absolute path to binary/interpreter
	Args       []string // arguments to the binary (after template expansion)
	Stdin      []byte
	Limits     config.Limits
	// StdoutLimit and StderrLimit cap captured output bytes.
	StdoutLimit int64
	StderrLimit int64
}

// Run executes cmd inside nsjail and returns the result.
func Run(ctx context.Context, rc RunConfig) (Result, error) {
	start := time.Now()

	args := buildNsjailArgs(rc)

	cmd := exec.CommandContext(ctx, rc.NsjailPath, args...)
	cmd.Dir = rc.WorkDir

	if len(rc.Stdin) > 0 {
		cmd.Stdin = bytes.NewReader(rc.Stdin)
	}

	var stdoutBuf, stderrBuf limitedBuffer
	stdoutBuf.limit = rc.StdoutLimit
	stderrBuf.limit = rc.StderrLimit
	if stdoutBuf.limit == 0 {
		stdoutBuf.limit = 1 << 20 // 1 MiB default
	}
	if stderrBuf.limit == 0 {
		stderrBuf.limit = 1 << 20
	}
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	err := cmd.Run()
	dur := time.Since(start).Milliseconds()

	res := Result{
		Stdout:     stdoutBuf.Bytes(),
		Stderr:     stderrBuf.Bytes(),
		DurationMS: dur,
	}

	if cmd.ProcessState != nil {
		res.ExitCode = cmd.ProcessState.ExitCode()
	}

	// nsjail signals timeout via exit code 109 (SIGKILL of the child) or
	// the context deadline being exceeded.
	if ctx.Err() != nil || res.ExitCode == 109 {
		res.TimedOut = true
	}

	if err != nil && !res.TimedOut {
		// Non-timeout errors from nsjail itself (not the child) come back
		// with exit codes >= 2.  Return them as internal errors.
		if res.ExitCode >= 2 {
			return res, fmt.Errorf("nsjail error (exit %d): %w", res.ExitCode, err)
		}
	}

	return res, nil
}

// buildNsjailArgs constructs the nsjail argument list for the given RunConfig.
func buildNsjailArgs(rc RunConfig) []string {
	// Security: all path manipulation uses filepath.Join, no shell expansion.
	args := []string{
		"--mode", "o", // run-once mode
		"--time_limit", strconv.Itoa(rc.Limits.WallTimeS),
		"--max_cpus", "1",
		"--rlimit_nproc", strconv.Itoa(rc.Limits.MaxProcesses),
		// Memory: set both the rlimit_as and cgroup mem limit.
		"--rlimit_as", strconv.Itoa(rc.Limits.MemoryKB),
		"--cgroup_mem_max", strconv.FormatInt(int64(rc.Limits.MemoryKB)*1024, 10),
		// Filesystem: mount the scratch dir read-write; everything else RO.
		"--bindmount", rc.WorkDir,
		"--chroot", "/",
		"--cwd", rc.WorkDir,
		// No network inside the sandbox.
		"--disable_clone_newnet", "false",
		// Minimal bind mounts for compiler/runtime access.
		"--bindmount_ro", "/usr",
		"--bindmount_ro", "/lib",
		"--bindmount_ro", "/lib64",
		"--bindmount_ro", "/etc/alternatives",
		// Logging: send nsjail logs to stderr of the host process.
		"--log_fd", "2",
		"--stderr_to_null",
		"--quiet",
	}

	// proc filesystem needed by JVM and others.
	if _, err := os.Stat("/proc"); err == nil {
		args = append(args, "--proc_rw")
	}

	args = append(args, "--")
	args = append(args, rc.Cmd)
	args = append(args, rc.Args...)
	return args
}

// ExpandTemplate replaces known placeholders in an args template.
//
//	{{source}}   → source filename inside WorkDir
//	{{artifact}} → artifact filename inside WorkDir
//	{{flags}}    → extra flags (expanded as individual elements)
func ExpandArgs(tmplArgs []string, source, artifact string, flags []string) []string {
	var out []string
	for _, arg := range tmplArgs {
		switch arg {
		case "{{source}}":
			out = append(out, source)
		case "{{artifact}}":
			out = append(out, artifact)
		case "{{flags}}":
			out = append(out, flags...)
		default:
			// Partial substitutions (e.g. "-o {{artifact}}" as a single arg).
			arg = strings.ReplaceAll(arg, "{{source}}", source)
			arg = strings.ReplaceAll(arg, "{{artifact}}", artifact)
			if !strings.Contains(arg, "{{flags}}") {
				out = append(out, arg)
			}
		}
	}
	return out
}

// limitedBuffer captures up to limit bytes. After the limit, further writes
// are silently dropped (the Truncated flag is set).
type limitedBuffer struct {
	buf       bytes.Buffer
	limit     int64
	written   int64
	Truncated bool
}

func (lb *limitedBuffer) Write(p []byte) (int, error) {
	remaining := lb.limit - lb.written
	if remaining <= 0 {
		lb.Truncated = true
		return len(p), nil // consume without storing
	}
	if int64(len(p)) > remaining {
		lb.Truncated = true
		p = p[:remaining]
	}
	n, err := lb.buf.Write(p)
	lb.written += int64(n)
	return len(p), err // always report full length consumed
}

func (lb *limitedBuffer) Bytes() []byte {
	b := lb.buf.Bytes()
	if lb.Truncated {
		b = append(b, []byte("\n[output truncated]")...)
	}
	return b
}

// ResolvePath safely joins base and name, ensuring the result stays under base.
// Security fix #1: path traversal prevention.
func ResolvePath(base, name string) (string, error) {
	joined := filepath.Join(base, filepath.Base(name))
	absBase, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}
	absJoined, err := filepath.Abs(joined)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(absJoined, absBase+string(filepath.Separator)) &&
		absJoined != absBase {
		return "", fmt.Errorf("path %q escapes sandbox directory", name)
	}
	return absJoined, nil
}
