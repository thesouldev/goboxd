// Package engine executes requests in sandboxes and determines verdicts.
package engine

import (
	"bytes"
	"context"
	"path"
	"sync"
	"time"

	"github.com/thesouldev/goboxd/internal/language"
	"github.com/thesouldev/goboxd/internal/sandbox"
	"github.com/thesouldev/goboxd/internal/scheduler"
)

// Status is the verdict for a command or a request.
type Status string

// Verdicts are independent of stderr content.
const (
	StatusOK             Status = "ok"
	StatusOutputMismatch Status = "output_mismatch"
	StatusCompileError   Status = "compile_error"
	StatusRuntimeError   Status = "runtime_error"
	StatusTimeLimit      Status = "time_limit"
	StatusMemoryLimit    Status = "memory_limit"
	StatusOutputLimit    Status = "output_limit"
)

// Match is the result of the output comparison.
type Match string

// MatchWhitespace indicates a difference only in leading or trailing whitespace.
const (
	MatchExact      Match = "exact"
	MatchWhitespace Match = "whitespace"
	MatchNone       Match = "none"
)

// Test is one input with an optional expected output.
type Test struct {
	Stdin    []byte
	Expected *[]byte
}

// RunRequest describes a compilation followed by one run per test.
type RunRequest struct {
	Pack          *language.Pack
	Files         []sandbox.File
	Source        string
	CompileArgs   []string
	CompileLimits language.Limits
	RunArgs       []string
	RunLimits     language.Limits
	Tests         []Test
}

// EvaluateRequest describes the evaluation of untrusted files by a trusted script.
type EvaluateRequest struct {
	Pack           *language.Pack
	Script         []byte
	EvaluatorFiles []sandbox.File
	Files          []sandbox.File
	Args           []string
	Stdin          []byte
	Limits         language.Limits
}

// CommandReport is the result of one command.
type CommandReport struct {
	Status   Status
	Match    Match
	ExitCode int
	Stdout   []byte
	Stderr   []byte
	CPUTime  time.Duration
	WallTime time.Duration
	Memory   int64
}

// RunReport is the result of a RunRequest. Compile is nil if the language has no
// compile step. Tests is empty after a compile error.
type RunReport struct {
	Status  Status
	Compile *CommandReport
	Tests   []CommandReport
}

// Engine executes requests.
type Engine struct {
	sandbox   sandbox.Sandbox
	scheduler *scheduler.Scheduler
	// memoryOverhead is added to the memory limit of each run.
	memoryOverhead int64
	observe        func(kind string, status Status)
}

// New returns an engine that calls observe after each command.
func New(box sandbox.Sandbox, s *scheduler.Scheduler, memoryOverhead int64, observe func(kind string, status Status)) *Engine {
	return &Engine{sandbox: box, scheduler: s, memoryOverhead: memoryOverhead, observe: observe}
}

// Run executes the compile step, if any, and all tests.
func (e *Engine) Run(ctx context.Context, req RunRequest) (RunReport, error) {
	runs := len(req.Tests)
	if req.Pack.Compile != nil {
		runs++
	}
	reservation, err := e.scheduler.Reserve(runs)
	if err != nil {
		return RunReport{}, err
	}
	defer reservation.Close()

	files := e.lazyWorkspace(req.Files, nil)
	defer files.close()

	report := RunReport{Status: StatusOK}
	if step := req.Pack.Compile; step != nil {
		compiled, err := e.command(ctx, reservation, files, "compile", *step, sandbox.Command{
			Args:   language.Expand(step.Command, req.Source, req.CompileLimits.MemoryMB, req.CompileArgs),
			Mode:   sandbox.ModeCompile,
			Limits: toLimits(req.CompileLimits),
		})
		if err != nil {
			return RunReport{}, err
		}
		if compiled.Status == StatusRuntimeError {
			compiled.Status = StatusCompileError
		}
		report.Compile = &compiled
		if compiled.Status != StatusOK {
			report.Status = StatusCompileError
			return report, nil
		}
	}

	report.Tests, err = e.tests(ctx, reservation, files, req)
	if err != nil {
		return RunReport{}, err
	}
	for _, test := range report.Tests {
		if test.Status != StatusOK {
			report.Status = test.Status
			break
		}
	}
	return report, nil
}

// tests executes all tests, including those after a failure.
func (e *Engine) tests(ctx context.Context, reservation *scheduler.Reservation, files *lazyWorkspace, req RunRequest) ([]CommandReport, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	args := language.Expand(req.Pack.Run.Command, req.Source, req.RunLimits.MemoryMB, req.RunArgs)
	reports := make([]CommandReport, len(req.Tests))
	var wg sync.WaitGroup
	for i, test := range req.Tests {
		wg.Go(func() {
			report, err := e.command(ctx, reservation, files, "run", req.Pack.Run, sandbox.Command{
				Args:   args,
				Stdin:  test.Stdin,
				Mode:   sandbox.ModeRun,
				Limits: toLimits(req.RunLimits),
			})
			if err != nil {
				cancel(err)
				return
			}
			if test.Expected != nil {
				report.Match = compare(report.Stdout, *test.Expected)
				if report.Status == StatusOK && report.Match != MatchExact {
					report.Status = StatusOutputMismatch
				}
			}
			reports[i] = report
		})
	}
	wg.Wait()
	return reports, context.Cause(ctx)
}

// Evaluate executes the evaluator script.
func (e *Engine) Evaluate(ctx context.Context, req EvaluateRequest) (CommandReport, error) {
	reservation, err := e.scheduler.Reserve(1)
	if err != nil {
		return CommandReport{}, err
	}
	defer reservation.Close()

	script := sandbox.File{Name: req.Pack.Source, Content: req.Script}
	files := e.lazyWorkspace(req.Files, append([]sandbox.File{script}, req.EvaluatorFiles...))
	defer files.close()

	source := path.Join(sandbox.PrivateDir, script.Name)
	// Request arguments follow the script path.
	args := language.Expand(req.Pack.Run.Command, source, req.Limits.MemoryMB, nil)
	return e.command(ctx, reservation, files, "evaluate", req.Pack.Run, sandbox.Command{
		Args:   append(args, req.Args...),
		Stdin:  req.Stdin,
		Mode:   sandbox.ModeEvaluate,
		Limits: toLimits(req.Limits),
	})
}

func (e *Engine) command(ctx context.Context, reservation *scheduler.Reservation, files *lazyWorkspace, kind string, step language.Step, command sandbox.Command) (CommandReport, error) {
	release, err := reservation.Acquire(ctx, command.Limits.Memory+e.memoryOverhead)
	if err != nil {
		return CommandReport{}, err
	}
	defer release()
	if command.Workspace, err = files.open(); err != nil {
		return CommandReport{}, err
	}
	result, err := e.sandbox.Run(ctx, command)
	if err != nil {
		return CommandReport{}, err
	}
	report := CommandReport{
		Status:   verdict(result, step.MemoryExitCode),
		ExitCode: result.ExitCode,
		Stdout:   result.Stdout,
		Stderr:   result.Stderr,
		CPUTime:  result.CPUTime,
		WallTime: result.WallTime,
		Memory:   result.Memory,
	}
	e.observe(kind, report.Status)
	return report, nil
}

func verdict(result sandbox.Result, memoryExitCode int) Status {
	switch result.Outcome {
	case sandbox.TimeLimit:
		return StatusTimeLimit
	case sandbox.MemoryLimit:
		return StatusMemoryLimit
	case sandbox.OutputLimit:
		return StatusOutputLimit
	}
	if result.ExitCode != 0 {
		// A forged exit code only changes the type of failure.
		if result.ExitCode == memoryExitCode {
			return StatusMemoryLimit
		}
		return StatusRuntimeError
	}
	return StatusOK
}

func compare(got, want []byte) Match {
	switch {
	case bytes.Equal(got, want):
		return MatchExact
	case bytes.Equal(bytes.TrimSpace(got), bytes.TrimSpace(want)):
		return MatchWhitespace
	default:
		return MatchNone
	}
}

func toLimits(l language.Limits) sandbox.Limits {
	return sandbox.Limits{
		CPUTime:   time.Duration(l.TimeMS) * time.Millisecond,
		Memory:    int64(l.MemoryMB) << 20,
		Processes: l.Processes,
		Output:    l.OutputKB << 10,
	}
}

// lazyWorkspace defers workspace creation to the first scheduled command, so
// queued requests do not allocate a tmpfs.
type lazyWorkspace struct {
	open  func() (sandbox.Workspace, error)
	close func()
}

func (e *Engine) lazyWorkspace(files, private []sandbox.File) *lazyWorkspace {
	var opened sandbox.Workspace
	open := sync.OnceValues(func() (sandbox.Workspace, error) {
		var err error
		opened, err = e.sandbox.NewWorkspace(files, private)
		return opened, err
	})
	return &lazyWorkspace{open: open, close: func() {
		if opened != nil {
			_ = opened.Close()
		}
	}}
}
