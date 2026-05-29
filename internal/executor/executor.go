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

	"gopkg.in/yaml.v3"

	"github.com/thesouldev/goboxd/internal/models"
)

// DefaultTimeout is used when the caller's context has no deadline.
const DefaultTimeout = 10 * time.Second

// LangConfig holds the compile and run commands for a language.
type LangConfig struct {
	Extension string   `yaml:"extension"`
	Filename  string   `yaml:"filename,omitempty"` // fixed filename (e.g. "Main.java"); empty = auto
	Compile   []string `yaml:"compile,omitempty"`  // empty for interpreted languages
	Run       []string `yaml:"run"`
}

// configFile is the top-level structure of languages.yaml.
type configFile struct {
	Languages map[string]LangConfig `yaml:"languages"`
}

// languages is the active registry, populated by LoadConfig.
var languages map[string]LangConfig

// LoadConfig reads a languages.yaml file and populates the registry.
func LoadConfig(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}

	var cfg configFile
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("parse config: %w", err)
	}

	if len(cfg.Languages) == 0 {
		return fmt.Errorf("no languages defined in %s", path)
	}

	// Normalize keys to lowercase.
	langs := make(map[string]LangConfig, len(cfg.Languages))
	for name, lc := range cfg.Languages {
		if len(lc.Run) == 0 {
			return fmt.Errorf("language %q: run command is required", name)
		}
		if lc.Extension == "" {
			return fmt.Errorf("language %q: extension is required", name)
		}
		langs[strings.ToLower(name)] = lc
	}

	languages = langs
	return nil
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

// RuntimeStatus describes whether a language's runtime is available.
type RuntimeStatus struct {
	Language  string `json:"language"`
	Ready     bool   `json:"ready"`
	Runtime   string `json:"runtime"`             // first binary checked
	Error     string `json:"error,omitempty"`
}

// CheckRuntimes verifies that every registered language has its compiler/interpreter on PATH.
func CheckRuntimes() []RuntimeStatus {
	results := make([]RuntimeStatus, 0, len(languages))
	for name, cfg := range languages {
		// The first element of compile (if present) or run is the binary we need.
		var binary string
		if len(cfg.Compile) > 0 {
			binary = cfg.Compile[0]
		} else {
			binary = cfg.Run[0]
		}

		status := RuntimeStatus{
			Language: name,
			Runtime:  binary,
		}

		if _, err := exec.LookPath(binary); err != nil {
			status.Ready = false
			status.Error = fmt.Sprintf("%s not found on PATH", binary)
		} else {
			status.Ready = true
		}

		results = append(results, status)
	}
	return results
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

	if ctx.Err() == context.DeadlineExceeded {
		resp.ExitCode = 124
		resp.Error = "execution timed out"
		return resp, false
	}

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
