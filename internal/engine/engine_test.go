package engine

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/thesouldev/goboxd/internal/language"
	"github.com/thesouldev/goboxd/internal/sandbox"
	"github.com/thesouldev/goboxd/internal/scheduler"
)

type fakeSandbox struct {
	run    func(sandbox.Command) (sandbox.Result, error)
	opened atomic.Int32
	closed atomic.Int32
}

func (f *fakeSandbox) NewWorkspace(_, _ []sandbox.File) (sandbox.Workspace, error) {
	f.opened.Add(1)
	return f, nil
}

func (f *fakeSandbox) Close() error {
	f.closed.Add(1)
	return nil
}

func (f *fakeSandbox) Run(_ context.Context, c sandbox.Command) (sandbox.Result, error) {
	return f.run(c)
}

func newEngine(run func(sandbox.Command) (sandbox.Result, error)) (*Engine, *fakeSandbox) {
	fake := &fakeSandbox{run: run}
	return New(fake, scheduler.New(4, 1<<30, time.Minute), 0, func(string, Status) {}), fake
}

var compiled = &language.Pack{
	Source:  "main.c",
	Compile: &language.Step{Command: []string{"cc", "{source}"}},
	Run:     language.Step{Command: []string{"./main"}},
}

func expect(s string) *[]byte {
	b := []byte(s)
	return &b
}

func TestVerdicts(t *testing.T) {
	tests := []struct {
		name       string
		result     sandbox.Result
		wantStatus Status
		wantMatch  Match
	}{
		{"exact", sandbox.Result{Stdout: []byte("42\n")}, StatusOK, MatchExact},
		{"whitespace", sandbox.Result{Stdout: []byte("42")}, StatusOutputMismatch, MatchWhitespace},
		{"wrong", sandbox.Result{Stdout: []byte("41\n")}, StatusOutputMismatch, MatchNone},
		{"right answer then crash", sandbox.Result{Stdout: []byte("42\n"), ExitCode: 139}, StatusRuntimeError, MatchExact},
		{"right answer then timeout", sandbox.Result{Stdout: []byte("42\n"), Outcome: sandbox.TimeLimit}, StatusTimeLimit, MatchExact},
		{"memory", sandbox.Result{Outcome: sandbox.MemoryLimit, ExitCode: 137}, StatusMemoryLimit, MatchNone},
		{"output", sandbox.Result{Outcome: sandbox.OutputLimit}, StatusOutputLimit, MatchNone},
		{"claims in stderr are ignored", sandbox.Result{Stdout: []byte("41"), Stderr: []byte("status: ok, time limit")}, StatusOutputMismatch, MatchNone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e, fake := newEngine(func(c sandbox.Command) (sandbox.Result, error) {
				if c.Mode == sandbox.ModeCompile {
					return sandbox.Result{}, nil
				}
				return tt.result, nil
			})
			report, err := e.Run(t.Context(), RunRequest{Pack: compiled, Source: "main.c", Tests: []Test{{Expected: expect("42\n")}}})
			if err != nil {
				t.Fatal(err)
			}
			if got := report.Tests[0]; got.Status != tt.wantStatus || got.Match != tt.wantMatch || report.Status != tt.wantStatus {
				t.Errorf("got %s/%s, overall %s", got.Status, got.Match, report.Status)
			}
			if fake.opened.Load() != 1 || fake.closed.Load() != 1 {
				t.Errorf("workspace opened %d and closed %d times", fake.opened.Load(), fake.closed.Load())
			}
		})
	}
}

func TestCompileErrorSkipsTests(t *testing.T) {
	e, _ := newEngine(func(c sandbox.Command) (sandbox.Result, error) {
		if c.Mode != sandbox.ModeCompile {
			t.Error("tests ran after a compile error")
		}
		return sandbox.Result{ExitCode: 1, Stderr: []byte("bad code")}, nil
	})
	report, err := e.Run(t.Context(), RunRequest{Pack: compiled, Source: "main.c", Tests: []Test{{}, {}}})
	if err != nil || report.Status != StatusCompileError || report.Compile.Status != StatusCompileError || len(report.Tests) != 0 {
		t.Errorf("report = %+v, err = %v", report, err)
	}
}

func TestAllTestsRunAfterFailure(t *testing.T) {
	e, _ := newEngine(func(c sandbox.Command) (sandbox.Result, error) {
		if string(c.Stdin) == "bad" {
			return sandbox.Result{ExitCode: 1}, nil
		}
		return sandbox.Result{}, nil
	})
	pack := &language.Pack{Run: language.Step{Command: []string{"x"}}}
	report, err := e.Run(t.Context(), RunRequest{Pack: pack, Tests: []Test{{Stdin: []byte("bad")}, {}, {}}})
	if err != nil {
		t.Fatal(err)
	}
	var got []Status
	for _, test := range report.Tests {
		got = append(got, test.Status)
	}
	if !slices.Equal(got, []Status{StatusRuntimeError, StatusOK, StatusOK}) || report.Compile != nil {
		t.Errorf("statuses = %v", got)
	}
}

func TestSandboxFailureIsAnError(t *testing.T) {
	broken := errors.New("broken")
	e, fake := newEngine(func(sandbox.Command) (sandbox.Result, error) { return sandbox.Result{}, broken })
	if _, err := e.Run(t.Context(), RunRequest{Pack: compiled, Tests: []Test{{}}}); !errors.Is(err, broken) {
		t.Errorf("compile: err = %v", err)
	}
	pack := &language.Pack{Run: language.Step{Command: []string{"x"}}}
	if _, err := e.Run(t.Context(), RunRequest{Pack: pack, Tests: []Test{{}, {}}}); !errors.Is(err, broken) {
		t.Errorf("tests: err = %v", err)
	}
	if fake.opened.Load() != fake.closed.Load() {
		t.Error("workspace leaked")
	}
}

func TestEvaluateCommand(t *testing.T) {
	var got sandbox.Command
	e, _ := newEngine(func(c sandbox.Command) (sandbox.Result, error) {
		got = c
		return sandbox.Result{Stdout: []byte("{}")}, nil
	})
	pack := &language.Pack{Source: "main.py", Run: language.Step{Command: []string{"python3", "{source}", "{args}"}}}
	report, err := e.Evaluate(t.Context(), EvaluateRequest{Pack: pack, Args: []string{"answer.zip"}})
	if err != nil || report.Status != StatusOK {
		t.Fatalf("report = %+v, err = %v", report, err)
	}
	if !slices.Equal(got.Args, []string{"python3", "/evaluator/main.py", "answer.zip"}) || got.Mode != sandbox.ModeEvaluate {
		t.Errorf("command = %+v", got)
	}
}
