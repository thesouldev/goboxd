// Package executor runs user-submitted code in supported languages.
package executor

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/thesouldev/goboxd/internal/models"
)

// DefaultTimeout is used when the caller's context has no deadline.
const DefaultTimeout = 10 * time.Second

// langConfig holds the compile and run commands for a language.
type langConfig struct {
	Extension string
	Filename  string   // fixed filename (e.g. "Main.java"); empty = auto
	Compile   []string // empty for interpreted languages
	Run       []string
}

// Placeholders: {file} = source path, {out} = binary path, {dir} = temp dir.
var languages = map[string]langConfig{
	"python": {Extension: ".py", Run: []string{"python3", "{file}"}},
	"bash":   {Extension: ".sh", Run: []string{"bash", "{file}"}},
	"node":   {Extension: ".js", Run: []string{"node", "{file}"}},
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

// SupportedLanguages returns all registered language names.
func SupportedLanguages() []string {
	out := make([]string, 0, len(languages))
	for k := range languages {
		out = append(out, k)
	}
	return out
}

// IsSupported checks if a language is in the registry (case-insensitive).
func IsSupported(lang string) bool {
	_, ok := languages[strings.ToLower(lang)]
	return ok
}

// Execute compiles (if needed) and runs the given code, returning the result.
func Execute(ctx context.Context, language, code string) models.RunResponse {
	cfg, ok := languages[strings.ToLower(language)]
	if !ok {
		return models.RunResponse{
			ExitCode: 1,
			Error:    fmt.Sprintf("unsupported language: %s", language),
		}
	}

	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, DefaultTimeout)
		defer cancel()
	}

	tmpDir, err := os.MkdirTemp("", "goboxd-*")
	if err != nil {
		return models.RunResponse{ExitCode: 1, Error: err.Error()}
	}
	defer os.RemoveAll(tmpDir)

	// Write source file.
	filename := cfg.Filename
	if filename == "" {
		filename = "code" + cfg.Extension
	}
	srcPath := filepath.Join(tmpDir, filename)
	if err := os.WriteFile(srcPath, []byte(code), 0644); err != nil {
		return models.RunResponse{ExitCode: 1, Error: err.Error()}
	}

	outPath := filepath.Join(tmpDir, "a.out")

	// Compile (compiled languages only).
	if len(cfg.Compile) > 0 {
		args := expand(cfg.Compile, srcPath, outPath, tmpDir)
		if resp, ok := run(ctx, args, tmpDir); !ok {
			return resp
		}
	}

	// Run.
	args := expand(cfg.Run, srcPath, outPath, tmpDir)
	resp, _ := run(ctx, args, tmpDir)
	return resp
}

// expand replaces {file}, {out}, and {dir} in a command template.
func expand(tmpl []string, file, out, dir string) []string {
	r := strings.NewReplacer("{file}", file, "{out}", out, "{dir}", dir)
	result := make([]string, len(tmpl))
	for i, s := range tmpl {
		result[i] = r.Replace(s)
	}
	return result
}

// run executes a command and returns the result. The bool is true on exit 0.
func run(ctx context.Context, argv []string, dir string) (models.RunResponse, bool) {
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	resp := models.RunResponse{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	if err == nil {
		return resp, true
	}

	// Timeout.
	if ctx.Err() == context.DeadlineExceeded {
		resp.ExitCode = 124
		resp.Error = "execution timed out"
		return resp, false
	}

	// Non-zero exit.
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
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
