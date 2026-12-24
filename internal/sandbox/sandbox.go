// Package sandbox executes commands in isolated environments.
package sandbox

import (
	"context"
	"time"
)

// Sandbox executes untrusted commands.
type Sandbox interface {
	// NewWorkspace creates the files of a request. Private files are readable
	// only in ModeEvaluate.
	NewWorkspace(files, private []File) (Workspace, error)
	// Run returns an error only for sandbox failures. Command failures are
	// reported in the Result.
	Run(ctx context.Context, command Command) (Result, error)
}

// Workspace contains the files of one request.
type Workspace interface {
	Close() error
}

// File is a workspace file with a relative path.
type File struct {
	Name    string
	Content []byte
}

// Limits defines the resource limits of one command.
type Limits struct {
	CPUTime   time.Duration
	Memory    int64
	Processes int
	Output    int
}

// Mode defines the privileges of a command and the persistence of its writes.
type Mode int

const (
	// ModeRun discards all writes.
	ModeRun Mode = iota
	// ModeCompile persists writes to the workspace.
	ModeCompile
	// ModeEvaluate runs as root inside the sandbox and discards all writes.
	ModeEvaluate
)

// WorkDir and PrivateDir are the mount points of the workspace files.
const (
	WorkDir    = "/work"
	PrivateDir = "/evaluator"
)

// Command describes one program execution.
type Command struct {
	Args      []string
	Stdin     []byte
	Workspace Workspace
	Mode      Mode
	Limits    Limits
}

// Outcome is the reason for the termination of a command.
type Outcome int

const (
	// Exited means the command terminated without intervention.
	Exited Outcome = iota
	// TimeLimit means the time limit was exceeded.
	TimeLimit
	// MemoryLimit means the memory limit was exceeded.
	MemoryLimit
	// OutputLimit means the output limit was exceeded.
	OutputLimit
)

// Result describes a completed command.
type Result struct {
	Outcome  Outcome
	ExitCode int
	Stdout   []byte
	Stderr   []byte
	CPUTime  time.Duration
	WallTime time.Duration
	Memory   int64
}
