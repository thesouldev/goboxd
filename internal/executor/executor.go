// Package executor provides language-aware code execution.
//
// It writes user-supplied source code to a temporary directory, optionally
// compiles it, runs it, and captures stdout, stderr, and the exit code.
package executor

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/thesouldev/goboxd/internal/models"
)

// DefaultTimeout is applied when the caller's context has no deadline.
const DefaultTimeout = 10 * time.Second

// langConfig describes how to compile and run a single language.
type langConfig struct {
	Extension string   // e.g. ".py"
	Filename  string   // fixed source filename (empty → auto-generated)
	Compile   []string // compile command template; empty for interpreted langs
	Run       []string // run command template
}

// Placeholder tokens replaced at execution time:
//
//	{file} → absolute path to the source file
//	{out}  → absolute path to the compiled binary (compiled langs only)
//	{dir}  → absolute path to the temp directory
var languages = map[string]langConfig{
	"python": {
		Extension: ".py",
		Run:       []string{"python3", "{file}"},
	},
	"bash": {
		Extension: ".sh",
		Run:       []string{"bash", "{file}"},
	},
	"node": {
		Extension: ".js",
		Run:       []string{"node", "{file}"},
	},
	"c": {
		Extension: ".c",
		Compile:   []string{"gcc", "-o", "{out}", "{file}"},
		Run:       []string{"{out}"},
	},
	"cpp": {
		Extension: ".cpp",
		Compile:   []string{"g++", "-o", "{out}", "{file}"},
		Run:       []string{"{out}"},
	},
	"java": {
		Extension: ".java",
		Filename:  "Main.java",
		Compile:   []string{"javac", "{file}"},
		Run:       []string{"java", "-cp", "{dir}", "Main"},
	},
}

// SupportedLanguages returns the list of registered language names.
func SupportedLanguages() []string {
	keys := make([]string, 0, len(languages))
	for k := range languages {
		keys = append(keys, k)
	}
	return keys
}

// IsSupported reports whether lang is a registered language.
func IsSupported(lang string) bool {
	_, ok := languages[strings.ToLower(lang)]
	return ok
}

// Execute runs the given source code in the specified language and returns the
// result. It respects ctx for cancellation and timeouts.
func Execute(ctx context.Context, language, code string) models.RunResponse {
	lang := strings.ToLower(language)
	cfg, ok := languages[lang]
	if !ok {
		return models.RunResponse{
			ExitCode: 1,
			Error:    fmt.Sprintf("unsupported language: %s", language),
		}
	}

	// Apply a default timeout if the caller has none.
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, DefaultTimeout)
		defer cancel()
	}

	// Create a temp directory for this execution.
	tmpDir, err := os.MkdirTemp("", "goboxd-*")
	if err != nil {
		return models.RunResponse{ExitCode: 1, Error: "failed to create temp dir: " + err.Error()}
	}
	defer os.RemoveAll(tmpDir)

	// Determine the source filename.
	filename := cfg.Filename
	if filename == "" {
		filename = "code" + cfg.Extension
	}
	srcPath := filepath.Join(tmpDir, filename)
	if err := os.WriteFile(srcPath, []byte(code), 0644); err != nil {
		return models.RunResponse{ExitCode: 1, Error: "failed to write source: " + err.Error()}
	}

	outPath := filepath.Join(tmpDir, "a.out")

	// Compile step (if needed).
	if len(cfg.Compile) > 0 {
		compileArgs := expandTemplate(cfg.Compile, srcPath, outPath, tmpDir)
		resp, ok := runCmd(ctx, compileArgs[0], compileArgs[1:], tmpDir)
		if !ok {
			// Compilation failed — return immediately.
			return resp
		}
	}

	// Run step.
	runArgs := expandTemplate(cfg.Run, srcPath, outPath, tmpDir)
	resp, _ := runCmd(ctx, runArgs[0], runArgs[1:], tmpDir)
	return resp
}

// expandTemplate replaces {file}, {out}, and {dir} placeholders in a command
// template.
func expandTemplate(tmpl []string, file, out, dir string) []string {
	result := make([]string, len(tmpl))
	for i, s := range tmpl {
		s = strings.ReplaceAll(s, "{file}", file)
		s = strings.ReplaceAll(s, "{out}", out)
		s = strings.ReplaceAll(s, "{dir}", dir)
		result[i] = s
	}
	return result
}

// runCmd executes a command and returns a RunResponse. The bool return value
// indicates whether the command exited successfully (exit code 0).
func runCmd(ctx context.Context, name string, args []string, dir string) (models.RunResponse, bool) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	resp := models.RunResponse{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			resp.ExitCode = 124 // same convention as `timeout(1)`
			resp.Error = "execution timed out"
			return resp, false
		}
		if exitErr, ok := err.(*exec.ExitError); ok {
			if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				resp.ExitCode = status.ExitStatus()
			} else {
				resp.ExitCode = 1
			}
		} else {
			resp.ExitCode = 1
			resp.Error = err.Error()
		}
		return resp, false
	}

	resp.ExitCode = 0
	return resp, true
}
