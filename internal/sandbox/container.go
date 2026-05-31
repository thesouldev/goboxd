package sandbox

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/aditya-191005/goboxd/internal/config"
	"github.com/aditya-191005/goboxd/internal/models"
)

func buildDockerArgs(
	workspace string,
	image string,
	command []string,
	limits *models.Limits,
) []string {

	memLimit := "128m"
	pidsLimit := "64"

	if limits != nil {
		if limits.MemoryKB > 0 {
			memLimit = fmt.Sprintf("%dk", limits.MemoryKB)
		}
		if limits.MaxProcesses > 0 {
			pidsLimit = fmt.Sprintf("%d", limits.MaxProcesses)
		}
	}

	args := []string{
		"run",
		"--rm",
		"-i",

		"--network",
		"none",

		"--memory",
		memLimit,

		"--cpus",
		"1",

		"--pids-limit",
		pidsLimit,

		"--read-only",

		"--cap-drop=ALL",
		"--cap-add=SETUID",
		"--cap-add=SETGID",
		"--cap-add=SETPCAP",

		"--security-opt",
		"no-new-privileges",

		"--tmpfs",
		"/tmp:rw,noexec,nosuid,size=16m",

		"-v",
		filepath.Clean(workspace) + ":/workspace:rw",

		"-w",
		"/workspace",

		image,
	}

	args = append(args, command...)

	return args
}

func runDockerCommand(
	workspace string,
	image string,
	command []string,
	stdin string,
	timeout time.Duration,
	limits *models.Limits,
) models.ExecutionResult {

	if limits != nil && limits.WallTimeS > 0 {
		timeout = time.Duration(limits.WallTimeS) * time.Second
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		timeout,
	)

	defer cancel()

	args := buildDockerArgs(
		workspace,
		image,
		command,
		limits,
	)

	cmd := exec.CommandContext(
		ctx,
		"docker",
		args...,
	)

	cmd.Stdin = strings.NewReader(stdin)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	stdoutWriter := &LimitedWriter{
		W: &stdout,
		N: MaxOutputSize,
	}

	stderrWriter := &LimitedWriter{
		W: &stderr,
		N: MaxOutputSize,
	}

	cmd.Stdout = io.MultiWriter(stdoutWriter)
	cmd.Stderr = io.MultiWriter(stderrWriter)

	start := time.Now()

	err := cmd.Run()

	duration := time.Since(start)

	result := models.ExecutionResult{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
		TimeMS: duration.Milliseconds(),
	}

	if stdoutWriter.N <= 0 || stderrWriter.N <= 0 {

		result.Error = "output limit exceeded"
		result.ExitCode = -2

		return result
	}

	if err == io.EOF {

		result.Error = "output limit exceeded"
		result.ExitCode = -2

		return result
	}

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

func CompileContainerized(
	language config.Language,
	workspace string,
) models.ExecutionResult {

	if len(language.Compile) == 0 {

		return models.ExecutionResult{
			ExitCode: 0,
		}
	}

	return runDockerCommand(
		workspace,
		language.Image,
		language.Compile,
		"",
		10*time.Second,
		language.Limits,
	)
}

func ExecuteContainerized(
	language config.Language,
	workspace string,
	stdin string,
) models.ExecutionResult {

	return runDockerCommand(
		workspace,
		language.Image,
		language.Run,
		stdin,
		5*time.Second,
		language.Limits,
	)
}
