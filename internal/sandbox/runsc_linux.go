package sandbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	runDir    = "/run/goboxd"
	stateDir  = runDir + "/state"
	emptyRoot = runDir + "/root"

	// sandboxMemory is the memory overhead of gVisor.
	sandboxMemory = 32 << 20
	// startupCPUAllowance is the CPU time of gVisor startup.
	startupCPUAllowance = 100 * time.Millisecond
	// wallTimeGrace covers sandbox startup and short waits.
	wallTimeGrace  = time.Second
	cleanupTimeout = 10 * time.Second
	pollInterval   = 10 * time.Millisecond

	// MemoryOverhead is the maximum memory of a run in excess of its limit.
	MemoryOverhead = sandboxMemory + workspaceSize

	// Exit code of runsc for internal errors. Commands can return the same code.
	exitRunscFailed = 128
	// Exit code of runsc after its sandbox was killed.
	exitKilled = 128 + int(syscall.SIGKILL)
)

// Runsc executes each command in a new gVisor sandbox.
type Runsc struct {
	image  string
	nextID atomic.Int64
}

// NewRunsc prepares cgroups and directories. The image is an EROFS file that
// contains the toolchains.
func NewRunsc(image string) (*Runsc, error) {
	if _, err := os.Stat(image); err != nil {
		return nil, err
	}
	if err := delegateCgroups(); err != nil {
		return nil, fmt.Errorf("prepare cgroups: %w", err)
	}
	for _, dir := range []string{runDir, stateDir, emptyRoot} {
		// Sandbox processes run as other users and require search permission.
		if err := os.MkdirAll(dir, 0o711); err != nil { //nolint:gosec
			return nil, err
		}
	}
	return &Runsc{image: image}, nil
}

// Run executes a command in a new sandbox and removes the sandbox.
func (r *Runsc) Run(ctx context.Context, command Command) (Result, error) {
	w, ok := command.Workspace.(*workspace)
	if !ok {
		return Result{}, errors.New("command has no workspace")
	}
	id := sandboxID(r.nextID.Add(1))
	bundle := filepath.Join(runDir, "bundle-"+id)
	if err := os.Mkdir(bundle, 0o700); err != nil {
		return Result{}, err
	}
	defer func() { _ = os.RemoveAll(bundle) }()

	spec, err := json.Marshal(ociSpec(id, r.image, command, w))
	if err != nil {
		return Result{}, err
	}
	if err := os.WriteFile(filepath.Join(bundle, "config.json"), spec, 0o600); err != nil {
		return Result{}, err
	}
	cg, err := newCgroup(id, command.Limits)
	if err != nil {
		return Result{}, fmt.Errorf("create cgroup: %w", err)
	}
	defer cg.remove()

	overlay := "all:memory"
	if command.Mode == ModeCompile {
		overlay = "none"
	}
	logFile := filepath.Join(bundle, "runsc.log")
	flags := []string{
		"--root=" + stateDir, "--log=" + logFile, "--platform=systrap", "--network=none",
		"--directfs=false", "--device-cgroup=best-effort", "--overlay2=" + overlay,
	}
	result, err := r.watch(ctx, cg, command, append(flags, "run", "--bundle="+bundle, id))
	if err != nil || result.Outcome != Exited || result.ExitCode != 0 {
		cg.kill()
		// A killed sandbox does not remove its own state.
		cleanup := runsc(append(flags, "delete", "--force", id))
		if err := cleanup.Start(); err == nil {
			timer := time.AfterFunc(cleanupTimeout, func() { _ = cleanup.Process.Kill() })
			_ = cleanup.Wait()
			timer.Stop()
		}
	}
	if err != nil {
		return Result{}, err
	}
	if result.Outcome == Exited && result.ExitCode == exitRunscFailed {
		if log, _ := os.ReadFile(logFile); len(log) > 0 { //nolint:gosec
			return Result{}, fmt.Errorf("runsc: %s", bytes.TrimSpace(log))
		}
	}
	return result, nil
}

// finished reports whether a command ended before its sandbox was killed. In rare
// cases gVisor does not terminate after the command has exited, until the wall
// time limit is reached. The exit code of the command is still reported.
func finished(exitCode int) bool {
	return exitCode >= 0 && exitCode != exitKilled && exitCode != exitRunscFailed
}

// runsc returns a command without the environment, which contains the API token.
func runsc(args []string) *exec.Cmd {
	cmd := exec.Command("runsc", args...) //nolint:gosec,noctx
	cmd.Env = []string{"PATH=/usr/local/bin:/usr/bin:/bin"}
	return cmd
}

// watch runs one sandbox and kills it on limit violation or cancellation.
func (r *Runsc) watch(ctx context.Context, cg cgroup, command Command, args []string) (Result, error) {
	const (
		running = iota
		stopTimeLimit
		stopOutputLimit
		stopCancelled
	)
	var stopped atomic.Int32
	stop := func(reason int32) {
		if stopped.CompareAndSwap(running, reason) {
			cg.kill()
		}
	}
	overflow := func() { stop(stopOutputLimit) }
	stdout := cappedBuffer{limit: command.Limits.Output, onOverflow: overflow}
	stderr := cappedBuffer{limit: command.Limits.Output, onOverflow: overflow}

	cmd := runsc(args)
	cmd.Stdin = bytes.NewReader(command.Stdin)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = 2 * time.Second

	cpuLimit := command.Limits.CPUTime + startupCPUAllowance
	start := time.Now()
	if err := cmd.Start(); err != nil {
		return Result{}, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	// Blocked processes use no CPU time, so wall time is limited separately.
	deadline := time.NewTimer(command.Limits.CPUTime + wallTimeGrace)
	defer deadline.Stop()
	var killedAt time.Time
	var waitErr error
wait:
	for {
		select {
		case waitErr = <-done:
			break wait
		case <-ctx.Done():
			stop(stopCancelled)
			ctx = context.WithoutCancel(ctx)
		case <-deadline.C:
			stop(stopTimeLimit)
		case <-ticker.C:
			if stopped.Load() != running {
				// Processes can join the cgroup after the first kill during startup.
				cg.kill()
				if killedAt.IsZero() {
					killedAt = time.Now()
				} else if time.Since(killedAt) > 2*time.Second {
					_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
				}
				continue
			}
			if used, err := cg.read("cpu.stat", "usage_usec"); err == nil && time.Duration(used)*time.Microsecond > cpuLimit {
				stop(stopTimeLimit)
			}
		}
	}

	var exitErr *exec.ExitError
	if waitErr != nil && !errors.As(waitErr, &exitErr) && !errors.Is(waitErr, exec.ErrWaitDelay) {
		return Result{}, waitErr
	}
	if stopped.Load() == stopCancelled {
		return Result{}, context.Canceled
	}
	usec, err := cg.read("cpu.stat", "usage_usec")
	if err != nil {
		return Result{}, err
	}
	kills, err := cg.read("memory.events", "oom_kill")
	if err != nil {
		return Result{}, err
	}
	// memory.peak requires Linux 5.19. The value is informational.
	peak, _ := cg.read("memory.peak", "")
	result := Result{
		ExitCode: cmd.ProcessState.ExitCode(),
		Stdout:   stdout.buffer.Bytes(),
		Stderr:   stderr.buffer.Bytes(),
		CPUTime:  time.Duration(usec) * time.Microsecond,
		WallTime: time.Since(start),
		Memory:   peak,
	}
	switch {
	case stopped.Load() == stopOutputLimit:
		result.Outcome = OutputLimit
	case kills > 0:
		result.Outcome = MemoryLimit
	case result.CPUTime > cpuLimit || stopped.Load() == stopTimeLimit && !finished(result.ExitCode):
		result.Outcome = TimeLimit
	}
	return result, nil
}
