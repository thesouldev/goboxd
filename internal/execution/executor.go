package execution

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/mohitgitgeek/goboxd/internal/languages"
	"github.com/mohitgitgeek/goboxd/internal/model"
)

const (
	maxFiles       = 20
	maxSourceBytes = 256 * 1024
	maxOutputBytes = 64 * 1024
)

type Executor interface {
	Execute(context.Context, model.ExecuteRequest) (model.ExecuteResponse, error)
}

type NSJailExecutor struct{ binary string }

func NewNSJailExecutor(binary string) *NSJailExecutor {
	if binary == "" {
		binary = "nsjail"
	}
	return &NSJailExecutor{binary: binary}
}

func (e *NSJailExecutor) Execute(ctx context.Context, request model.ExecuteRequest) (model.ExecuteResponse, error) {
	definition, err := languages.Get(request.Language)
	if err != nil {
		return model.ExecuteResponse{}, err
	}
	if err := validate(request, definition.MainFile); err != nil {
		return model.ExecuteResponse{}, err
	}

	timeout := time.Duration(request.TimeoutMS) * time.Millisecond
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	if timeout > 10*time.Second {
		return model.ExecuteResponse{}, errors.New("timeout_ms must be between 1 and 10000")
	}
	memory := request.MemoryLimitMB
	if memory == 0 {
		memory = 128
	}
	if memory < 16 || memory > 512 {
		return model.ExecuteResponse{}, errors.New("memory_limit_mb must be between 16 and 512")
	}

	dir, err := os.MkdirTemp("", "goboxd-")
	if err != nil {
		return model.ExecuteResponse{}, err
	}
	defer os.RemoveAll(dir)

	for _, file := range request.Files {
		path := filepath.Join(dir, file.Name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return model.ExecuteResponse{}, err
		}
		if err := os.WriteFile(path, []byte(file.Content), 0o600); err != nil {
			return model.ExecuteResponse{}, err
		}
	}

	if len(definition.Compile) > 0 {
		result := e.run(ctx, dir, definition.Compile, "", timeout, memory)
		if result.ExitCode != 0 {
			return model.ExecuteResponse{
				Stderr: result.Stderr, ExitCode: result.ExitCode,
				DurationMS: result.DurationMS, OutputTruncated: result.OutputTruncated,
			}, nil
		}
	}
	if len(request.TestCases) == 0 {
		return e.run(ctx, dir, definition.Run, request.Stdin, timeout, memory), nil
	}

	response := model.ExecuteResponse{Tests: make([]model.TestResult, 0, len(request.TestCases))}
	for _, test := range request.TestCases {
		result := e.run(ctx, dir, definition.Run, test.Stdin, timeout, memory)
		result.Passed = result.ExitCode == 0 && strings.TrimSpace(result.Stdout) == strings.TrimSpace(test.ExpectedStdout)
		response.Tests = append(response.Tests, result)
	}
	return response, nil
}

func validate(request model.ExecuteRequest, mainFile string) error {
	if len(request.Files) == 0 || len(request.Files) > maxFiles {
		return fmt.Errorf("files must contain between 1 and %d files", maxFiles)
	}
	total, foundMain := 0, false
	for _, file := range request.Files {
		if !validFilename(file.Name) {
			return fmt.Errorf("invalid file name %q", file.Name)
		}
		total += len(file.Content)
		foundMain = foundMain || file.Name == mainFile
	}
	if total > maxSourceBytes {
		return fmt.Errorf("source exceeds %d bytes", maxSourceBytes)
	}
	if !foundMain {
		return fmt.Errorf("%s is required for %s", mainFile, request.Language)
	}
	return nil
}

func validFilename(name string) bool {
	if name == "" || strings.ContainsRune(name, '\x00') || filepath.IsAbs(name) {
		return false
	}
	clean := filepath.Clean(name)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return false
	}
	for _, part := range strings.Split(clean, string(filepath.Separator)) {
		if strings.HasPrefix(part, ".") {
			return false
		}
	}
	return clean == name
}

func (e *NSJailExecutor) run(parent context.Context, dir string, command []string, stdin string, timeout time.Duration, memory int) model.TestResult {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	started := time.Now()

	args := []string{
		"--mode", "o", "--quiet", "--time_limit", fmt.Sprint(max(1, int(timeout.Seconds()))),
		"--rlimit_as", fmt.Sprint(memory), "--clone_newnet", "--user", "99999", "--group", "99999",
		"--cwd", "/work", "--bindmount", dir + ":/work", "--",
	}
	args = append(args, command...)
	cmd := exec.CommandContext(ctx, e.binary, args...)
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr cappedBuffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()

	result := model.TestResult{
		Stdout: stdout.String(), Stderr: stderr.String(), DurationMS: time.Since(started).Milliseconds(),
		OutputTruncated: stdout.truncated || stderr.truncated,
	}
	if ctx.Err() == context.DeadlineExceeded {
		result.ExitCode = 124
		result.Stderr = appendMessage(result.Stderr, "execution timed out")
		return result
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		result.ExitCode = exitErr.ExitCode()
	} else if err != nil {
		result.ExitCode = 1
		result.Stderr = appendMessage(result.Stderr, err.Error())
	}
	return result
}

func appendMessage(existing, message string) string {
	if existing == "" {
		return message
	}
	return existing + "\n" + message
}

type cappedBuffer struct {
	bytes.Buffer
	truncated bool
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	remaining := maxOutputBytes - b.Len()
	if remaining <= 0 {
		b.truncated = true
		return len(p), nil
	}
	if len(p) > remaining {
		_, _ = b.Buffer.Write(p[:remaining])
		b.truncated = true
		return len(p), nil
	}
	return b.Buffer.Write(p)
}

func max(a, b int) int { if a > b { return a }; return b }
