package sandbox

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/BriefJarl/goboxd-sandbox/internal/security"
)

type ExecutionResult struct {
	Stdout   string
	Stderr   string
	Err      error
	TimedOut bool
}

func ExecutePython(ws *Workspace, stdin string) ExecutionResult {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	cmd := exec.CommandContext(
		ctx,
		"python3",
		filepath.Join(ws.Dir, "solution.py"),
	)

	cmd.Stdin = strings.NewReader(stdin)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	if ctx.Err() == context.DeadlineExceeded {
		return ExecutionResult{
			Stdout: security.TruncateOutput(
				stdout.String(),
			),
			Stderr:   "time limit exceeded",
			Err:      context.DeadlineExceeded,
			TimedOut: true,
		}
	}

	return ExecutionResult{
		Stdout: security.TruncateOutput(
			stdout.String(),
		),
		Stderr:   stderr.String(),
		Err:      err,
		TimedOut: false,
	}
}

func ExecuteCPP(ws *Workspace, stdin string) ExecutionResult {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sourceFile := filepath.Join(ws.Dir, "solution.cpp")
	binaryFile := filepath.Join(ws.Dir, "solution")

	compileCmd := exec.CommandContext(
		ctx,
		"g++",
		"-O2",
		sourceFile,
		"-o",
		binaryFile,
	)

	var compileErr bytes.Buffer
	compileCmd.Stderr = &compileErr

	err := compileCmd.Run()

	if err != nil {
		return ExecutionResult{
			Stdout:   "",
			Stderr:   compileErr.String(),
			Err:      err,
			TimedOut: false,
		}
	}

	runCmd := exec.CommandContext(
		ctx,
		binaryFile,
	)

	runCmd.Stdin = strings.NewReader(stdin)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	runCmd.Stdout = &stdout
	runCmd.Stderr = &stderr

	err = runCmd.Run()

	if ctx.Err() == context.DeadlineExceeded {
		return ExecutionResult{
			Stdout: security.TruncateOutput(
				stdout.String(),
			),
			Stderr:   "time limit exceeded",
			Err:      context.DeadlineExceeded,
			TimedOut: true,
		}
	}

	return ExecutionResult{
		Stdout: security.TruncateOutput(
			stdout.String(),
		),
		Stderr:   stderr.String(),
		Err:      err,
		TimedOut: false,
	}
}
