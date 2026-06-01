package executor

import (
	"context"
	"strings"
	"time"

	"github.com/thesouldev/goboxd/internal/config"
	"github.com/thesouldev/goboxd/internal/judge"
	"github.com/thesouldev/goboxd/internal/uid"
)

const (
	BuildStatusOK            = "ok"
	BuildStatusFailed        = "failed"
	BuildStatusInternalError = "internal_error"

	TestStatusAccepted                 = judge.StatusAccepted
	TestStatusWrongOutput              = judge.StatusWrongOutput
	TestStatusOutputWhitespaceMismatch = judge.StatusOutputWhitespaceMismatch
	TestStatusTimeExceeded             = "time_exceeded"
	TestStatusMemoryExceeded           = "memory_exceeded"
	TestStatusRuntimeError             = "runtime_error"
	TestStatusNotExecuted              = "not_executed"
	TestStatusInternalError            = "internal_error"
)

type TestCase struct {
	Stdin          string
	ExpectedStdout string
}

type ExecRequest struct {
	Language         config.Language
	Source           string
	SourceFilename   string
	ArtifactFilename string
	BuildFlags       []string
	RunFlags         []string
	BuildLimits      *config.Limits
	RunLimits        *config.Limits
	Tests            []TestCase
}

type BuildResult struct {
	Status     string
	Stdout     string
	Stderr     string
	DurationMs int64
	CPUTimeMs  int64
}

type TestResult struct {
	Status       string
	Stdout       string
	Stderr       string
	DurationMs   int64
	CPUTimeMs    int64
	MemoryPeakKB int64
}

type RunResult struct {
	Status     string
	Build      BuildResult
	Tests      []TestResult
	WallTimeMs int64
	CPUTimeMs  int64
}

type Executor struct{}

func New() *Executor {
	return &Executor{}
}

func (e *Executor) Run(ctx context.Context, req ExecRequest) (RunResult, error) {
	start := time.Now()
	uidVal, gidVal := uid.Next()

	ws, err := NewWorkspace(uidVal, gidVal)
	if err != nil {
		return RunResult{Status: TestStatusInternalError}, err
	}
	defer ws.Close()

	if err := ws.WriteSource(req.SourceFilename, req.Source); err != nil {
		return RunResult{Status: TestStatusInternalError}, err
	}

	buildResult := BuildResult{Status: BuildStatusOK}
	cpuTotal := time.Duration(0)

	if req.Language.Build != nil {
		limits := applyLimits(req.Language.Build.Limits, req.BuildLimits)
		args := config.ResolveArgs(req.Language.Build.Args, config.ResolveContext{
			Source:   req.SourceFilename,
			Artifact: req.ArtifactFilename,
			Flags:    req.BuildFlags,
		})

		jailRes, err := RunInJail(ws.Dir, req.Language.Build.Cmd, args, limits, uidVal, gidVal, nil)
		if err != nil {
			return RunResult{Status: TestStatusInternalError}, err
		}

		buildResult.Stdout = jailRes.Stdout
		buildResult.Stderr = jailRes.Stderr
		buildResult.DurationMs = jailRes.WallTime.Milliseconds()
		buildResult.CPUTimeMs = jailRes.CPUTime.Milliseconds()
		cpuTotal += jailRes.CPUTime

		if jailRes.ExitCode != 0 {
			buildResult.Status = BuildStatusFailed
			return finalizeFailure(req.Tests, buildResult, start, cpuTotal)
		}
	}

	testResults := make([]TestResult, 0, len(req.Tests))
	finalStatus := TestStatusAccepted
	for _, tc := range req.Tests {
		select {
		case <-ctx.Done():
			return RunResult{Status: TestStatusInternalError}, ctx.Err()
		default:
		}

		limits := applyLimits(req.Language.Run.Limits, req.RunLimits)
		args := config.ResolveArgs(req.Language.Run.Args, config.ResolveContext{
			Source:   req.SourceFilename,
			Artifact: req.ArtifactFilename,
			Flags:    req.RunFlags,
		})

		jailRes, err := RunInJail(ws.Dir, req.Language.Run.Cmd, args, limits, uidVal, gidVal, []byte(tc.Stdin))
		if err != nil {
			return RunResult{Status: TestStatusInternalError}, err
		}

		status := statusFromJail(jailRes, tc.ExpectedStdout)
		if finalStatus == TestStatusAccepted && status != TestStatusAccepted {
			finalStatus = status
		}

		testResults = append(testResults, TestResult{
			Status:       status,
			Stdout:       jailRes.Stdout,
			Stderr:       jailRes.Stderr,
			DurationMs:   jailRes.WallTime.Milliseconds(),
			CPUTimeMs:    jailRes.CPUTime.Milliseconds(),
			MemoryPeakKB: 0,
		})
		cpuTotal += jailRes.CPUTime
	}

	return RunResult{
		Status:     finalStatus,
		Build:      buildResult,
		Tests:      testResults,
		WallTimeMs: time.Since(start).Milliseconds(),
		CPUTimeMs:  cpuTotal.Milliseconds(),
	}, nil
}

func finalizeFailure(tests []TestCase, build BuildResult, start time.Time, cpuTotal time.Duration) (RunResult, error) {
	res := RunResult{
		Status:     "build_failed",
		Build:      build,
		WallTimeMs: time.Since(start).Milliseconds(),
		CPUTimeMs:  cpuTotal.Milliseconds(),
	}
	res.Tests = make([]TestResult, 0, len(tests))
	for range tests {
		res.Tests = append(res.Tests, TestResult{Status: TestStatusNotExecuted})
	}
	return res, nil
}

func applyLimits(base config.Limits, override *config.Limits) config.Limits {
	if override == nil {
		return base
	}
	if override.WallTimeS > 0 {
		base.WallTimeS = override.WallTimeS
	}
	if override.MemoryKB > 0 {
		base.MemoryKB = override.MemoryKB
	}
	if override.MaxProcesses > 0 {
		base.MaxProcesses = override.MaxProcesses
	}
	return base
}

func statusFromJail(res *JailResult, expected string) string {
	if res.ExitCode == 0 {
		return judge.Compare(res.Stdout, expected)
	}
	logLower := strings.ToLower(res.Log)
	if strings.Contains(logLower, "time") && strings.Contains(logLower, "limit") {
		return TestStatusTimeExceeded
	}
	if strings.Contains(logLower, "rlimit_as") || strings.Contains(logLower, "memory") {
		return TestStatusMemoryExceeded
	}
	return TestStatusRuntimeError
}
