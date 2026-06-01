package runner

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"goboxd/internal/language"
	"goboxd/internal/sandbox"
)

type commandInvocation struct {
	program string
	args    []string
}

type commandResult struct {
	stdout          string
	stderr          string
	exitCode        int
	durationMS      int64
	timedOut        bool
	stdoutTruncated bool
	stderrTruncated bool
}

type executionRequest struct {
	invocation commandInvocation
	workDir    string
	stdin      string
	limits     language.Limits
	stdoutCap  int64
	stderrCap  int64
}

type commandExecutor interface {
	Execute(context.Context, executionRequest) (commandResult, error)
}

type directCommandExecutor struct{}

func (e directCommandExecutor) Execute(ctx context.Context, req executionRequest) (commandResult, error) {
	return executeCommand(
		ctx,
		req.invocation,
		req.workDir,
		req.stdin,
		req.limits,
		req.stdoutCap,
		req.stderrCap,
	)
}

type sandboxCommandExecutor struct {
	binary string
}

func (e sandboxCommandExecutor) Execute(ctx context.Context, req executionRequest) (commandResult, error) {
	command, err := sandbox.BuildNSJailCommand(sandbox.NSJailConfig{
		Binary:  e.binary,
		WorkDir: req.workDir,
		Limits:  sandboxLimits(req.limits),
		Command: sandboxChildCommand(req.invocation),
	})
	if err != nil {
		return commandResult{}, &SandboxError{Err: err}
	}

	result, err := executeCommand(
		ctx,
		commandInvocation{
			program: command.Program,
			args:    command.Args,
		},
		"",
		req.stdin,
		req.limits,
		req.stdoutCap,
		req.stderrCap,
	)
	if err != nil {
		return result, &SandboxError{Err: err}
	}

	return result, nil
}

func sandboxLimits(limits language.Limits) sandbox.Limits {
	return sandbox.Limits{
		WallTimeMS:   limits.WallTimeMS,
		MemoryKB:     limits.MemoryKB,
		MaxProcesses: limits.MaxProcesses,
	}
}

func sandboxChildCommand(invocation commandInvocation) sandbox.Command {
	if strings.Contains(invocation.program, "/") {
		return sandbox.Command{
			Program: invocation.program,
			Args:    invocation.args,
		}
	}

	args := make([]string, 0, len(invocation.args)+1)
	args = append(args, invocation.program)
	args = append(args, invocation.args...)

	return sandbox.Command{
		Program: "/usr/bin/env",
		Args:    args,
	}
}

func expandCommand(command language.Command, sourceFilename, artifactFilename string, flags []string) commandInvocation {
	invocation := commandInvocation{
		program: expandCommandPart(command.Program, sourceFilename, artifactFilename),
		args:    make([]string, 0, len(command.Args)+len(flags)),
	}

	for _, arg := range command.Args {
		invocation.args = append(invocation.args, expandCommandPart(arg, sourceFilename, artifactFilename))
	}

	invocation.args = append(invocation.args, flags...)

	return invocation
}

func expandCommandPart(part, sourceFilename, artifactFilename string) string {
	part = strings.ReplaceAll(part, language.SourcePlaceholder, sourceFilename)
	part = strings.ReplaceAll(part, language.ArtifactPlaceholder, artifactFilename)
	return part
}

func executeCommand(
	ctx context.Context,
	invocation commandInvocation,
	workDir string,
	stdin string,
	limits language.Limits,
	stdoutCap int64,
	stderrCap int64,
) (commandResult, error) {
	if invocation.program == "" {
		return commandResult{}, fmt.Errorf("command program is required")
	}

	stepCtx := ctx
	cancel := func() {}
	if limits.WallTimeMS > 0 {
		stepCtx, cancel = context.WithTimeout(ctx, time.Duration(limits.WallTimeMS)*time.Millisecond)
	}
	defer cancel()

	var stdout cappedBuffer
	stdout.max = stdoutCap
	var stderr cappedBuffer
	stderr.max = stderrCap

	cmd := exec.CommandContext(stepCtx, invocation.program, invocation.args...)
	cmd.Dir = workDir
	cmd.Stdin = strings.NewReader(stdin)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	start := time.Now()
	err := cmd.Run()
	durationMS := time.Since(start).Milliseconds()

	result := commandResult{
		stdout:          stdout.String(),
		stderr:          stderr.String(),
		exitCode:        0,
		durationMS:      durationMS,
		stdoutTruncated: stdout.truncated,
		stderrTruncated: stderr.truncated,
	}

	if errors.Is(stepCtx.Err(), context.DeadlineExceeded) {
		result.timedOut = true
		result.exitCode = -1
		return result, nil
	}

	if err == nil {
		return result, nil
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		result.exitCode = exitErr.ExitCode()
		return result, nil
	}

	return result, fmt.Errorf("start command %q: %w", invocation.program, err)
}
