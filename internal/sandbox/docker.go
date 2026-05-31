package sandbox

import (
	"bytes"
	"context"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/aditya-191005/goboxd/internal/models"
)

func ExecutePythonDocker(
	workspace string,
	sourceFile string,
	stdin string,
) models.ExecutionResult {

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	containerPath := "/workspace/solution.py"

	cmd := exec.CommandContext(
		ctx,
		"docker",
		"run",
		"--rm",
		"-i",

		// Disable networking
		"--network",
		"none",

		// Memory limit
		"--memory",
		"128m",

		// CPU limit
		"--cpus",
		"1",

		// Mount workspace
		"-v",
		filepath.Clean(workspace)+":/workspace",

		// Working directory
		"-w",
		"/workspace",

		// Python runtime image
		"python:3.12-alpine",

		// Command
		"python",
		containerPath,
	)

	cmd.Stdin = strings.NewReader(stdin + "\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = io.MultiWriter(
		&LimitedWriter{
			W: &stdout,
			N: MaxOutputSize,
		},
	)

	cmd.Stderr = io.MultiWriter(
		&LimitedWriter{
			W: &stderr,
			N: MaxOutputSize,
		},
	)

	err := cmd.Run()

	result := models.ExecutionResult{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	// Output exceeded limit
	if err == io.EOF {

		result.Error = "output limit exceeded"
		result.ExitCode = -2

		return result
	}

	// Timeout
	if ctx.Err() == context.DeadlineExceeded {

		result.Error = "execution timed out"
		result.ExitCode = -1

		return result
	}

	if err != nil {

		result.Error = err.Error()

		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		}

		return result
	}

	result.ExitCode = 0

	return result
}
