package sandbox

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"time"
)

type ExecutionResult struct {
	Stdout string
	Stderr string
	Err    error
}

func ExecutePython(ws *Workspace) ExecutionResult {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	cmd := exec.CommandContext(
		ctx,
		"python3",
		filepath.Join(ws.Dir, "solution.py"),
	)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	return ExecutionResult{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
		Err:    err,
	}
}

func ExecuteCPP(ws *Workspace) ExecutionResult {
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
			Stdout: "",
			Stderr: compileErr.String(),
			Err:    err,
		}
	}

	runCmd := exec.CommandContext(
		ctx,
		binaryFile,
	)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	runCmd.Stdout = &stdout
	runCmd.Stderr = &stderr

	err = runCmd.Run()

	return ExecutionResult{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
		Err:    err,
	}
}
