// Package runner contains build and execution orchestration.
package runner

import (
	"context"
	"errors"
	"fmt"

	"goboxd/internal/language"
)

// Runner executes a validated run request.
type Runner interface {
	Run(context.Context, Request) (Result, error)
}

// Request is the runner-owned form of a validated /run request.
type Request struct {
	Language         language.Definition
	Source           string
	SourceFilename   string
	ArtifactFilename string
	Build            Step
	Run              Step
	Tests            []Test
}

// Step contains the effective options for one build or run step.
type Step struct {
	Flags  []string
	Limits language.Limits
}

// Test is one test case to execute.
type Test struct {
	Stdin          string
	ExpectedStdout string
}

// Result is the complete outcome returned by a runner.
type Result struct {
	Status string
	Build  BuildResult
	Tests  []TestResult
}

// BuildResult describes the build step.
type BuildResult struct {
	Status     string
	Stdout     string
	Stderr     string
	DurationMS int64
}

// TestResult describes one executed test.
type TestResult struct {
	Status       string
	Stdout       string
	Stderr       string
	DurationMS   int64
	MemoryPeakKB int64
}

// WorkspaceError marks failures while creating, writing, or removing a workspace.
type WorkspaceError struct {
	Err error
}

func (e *WorkspaceError) Error() string {
	return fmt.Sprintf("workspace error: %v", e.Err)
}

func (e *WorkspaceError) Unwrap() error {
	return e.Err
}

// IsWorkspaceError reports whether err came from workspace lifecycle work.
func IsWorkspaceError(err error) bool {
	var workspaceErr *WorkspaceError
	return errors.As(err, &workspaceErr)
}

// SandboxError marks failures while starting or configuring the sandbox backend.
type SandboxError struct {
	Err error
}

func (e *SandboxError) Error() string {
	return fmt.Sprintf("sandbox error: %v", e.Err)
}

func (e *SandboxError) Unwrap() error {
	return e.Err
}

// IsSandboxError reports whether err came from the sandbox backend.
func IsSandboxError(err error) bool {
	var sandboxErr *SandboxError
	return errors.As(err, &sandboxErr)
}

// LocalRunner owns workspace lifecycle and command execution.
type LocalRunner struct {
	JailRoot               string
	MaxCapturedStdoutBytes int64
	MaxCapturedStderrBytes int64
	executor               commandExecutor
}

// NewLocalRunner returns a direct host executor for unit tests and local debugging.
func NewLocalRunner(jailRoot string, maxCapturedStdoutBytes, maxCapturedStderrBytes int64) *LocalRunner {
	return &LocalRunner{
		JailRoot:               jailRoot,
		MaxCapturedStdoutBytes: maxCapturedStdoutBytes,
		MaxCapturedStderrBytes: maxCapturedStderrBytes,
		executor:               directCommandExecutor{},
	}
}

// NewSandboxedRunner returns the default Stage 1 nsjail-backed command runner.
func NewSandboxedRunner(jailRoot string, maxCapturedStdoutBytes, maxCapturedStderrBytes int64) *LocalRunner {
	return NewSandboxedRunnerWithBinary(jailRoot, maxCapturedStdoutBytes, maxCapturedStderrBytes, "")
}

// NewSandboxedRunnerWithBinary returns an nsjail-backed runner using a specific nsjail binary.
func NewSandboxedRunnerWithBinary(jailRoot string, maxCapturedStdoutBytes, maxCapturedStderrBytes int64, binary string) *LocalRunner {
	return &LocalRunner{
		JailRoot:               jailRoot,
		MaxCapturedStdoutBytes: maxCapturedStdoutBytes,
		MaxCapturedStderrBytes: maxCapturedStderrBytes,
		executor:               sandboxCommandExecutor{binary: binary},
	}
}

// Run creates a workspace, writes source, builds when needed, and executes all tests.
func (r *LocalRunner) Run(ctx context.Context, req Request) (result Result, err error) {
	workspace, err := NewWorkspace(r.JailRoot)
	if err != nil {
		return Result{}, &WorkspaceError{Err: err}
	}

	defer func() {
		cleanupErr := workspace.Cleanup()
		if cleanupErr == nil {
			return
		}

		if err == nil {
			err = &WorkspaceError{Err: cleanupErr}
			return
		}

		err = fmt.Errorf("%w; cleanup failed: %v", err, cleanupErr)
	}()

	if _, err := workspace.WriteSource(req.SourceFilename, req.Source); err != nil {
		return Result{}, &WorkspaceError{Err: err}
	}

	result = Result{
		Build: BuildResult{Status: BuildStatusOK},
		Tests: make([]TestResult, 0, len(req.Tests)),
	}

	if req.Language.BuildCommand != nil {
		build, err := r.runBuild(ctx, workspace, req)
		if err != nil {
			return Result{}, err
		}
		result.Build = build

		if build.Status != BuildStatusOK {
			result.Tests = notExecutedTests(len(req.Tests))
			result.Status = topLevelStatus(result.Build, result.Tests)
			return result, nil
		}
	}

	for _, test := range req.Tests {
		testResult, err := r.runTest(ctx, workspace, req, test)
		if err != nil {
			return Result{}, err
		}
		result.Tests = append(result.Tests, testResult)
	}

	result.Status = topLevelStatus(result.Build, result.Tests)
	return result, nil
}

func (r *LocalRunner) runBuild(ctx context.Context, workspace *Workspace, req Request) (BuildResult, error) {
	commandResult, err := r.commandExecutor().Execute(ctx, executionRequest{
		invocation: expandCommand(*req.Language.BuildCommand, req.SourceFilename, req.ArtifactFilename, req.Build.Flags),
		workDir:    workspace.Dir,
		limits:     req.Build.Limits,
		stdoutCap:  r.MaxCapturedStdoutBytes,
		stderrCap:  r.MaxCapturedStderrBytes,
	})
	if err != nil {
		return BuildResult{}, err
	}

	return BuildResult{
		Status:     buildStatusFromCommand(commandResult),
		Stdout:     commandResult.stdout,
		Stderr:     commandResult.stderr,
		DurationMS: commandResult.durationMS,
	}, nil
}

func (r *LocalRunner) runTest(ctx context.Context, workspace *Workspace, req Request, test Test) (TestResult, error) {
	commandResult, err := r.commandExecutor().Execute(ctx, executionRequest{
		invocation: expandCommand(req.Language.RunCommand, req.SourceFilename, req.ArtifactFilename, req.Run.Flags),
		workDir:    workspace.Dir,
		stdin:      test.Stdin,
		limits:     req.Run.Limits,
		stdoutCap:  r.MaxCapturedStdoutBytes,
		stderrCap:  r.MaxCapturedStderrBytes,
	})
	if err != nil {
		return TestResult{}, err
	}

	return TestResult{
		Status:       testStatusFromCommand(commandResult, test.ExpectedStdout),
		Stdout:       commandResult.stdout,
		Stderr:       commandResult.stderr,
		DurationMS:   commandResult.durationMS,
		MemoryPeakKB: 0,
	}, nil
}

func notExecutedTests(count int) []TestResult {
	tests := make([]TestResult, count)
	for i := range tests {
		tests[i] = TestResult{Status: TestStatusNotExecuted}
	}
	return tests
}

func (r *LocalRunner) commandExecutor() commandExecutor {
	if r.executor == nil {
		return directCommandExecutor{}
	}

	return r.executor
}
