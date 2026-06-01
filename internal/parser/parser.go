// Package parser converts the raw http request to be used by nsjail
package parser

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/thesouldev/goboxd/internal/config"
)

// Request represents the top-level structure of the JSON payload.
type Request struct {
	Language         string     `json:"language"`
	Source           string     `json:"source"`
	SourceFilename   string     `json:"source_filename"`
	ArtifactFilename string     `json:"artifact_filename"`
	Build            Task       `json:"build"`
	Run              Task       `json:"run"`
	Tests            []TestCase `json:"tests,omitempty"`
}

// Task defines the limits and compiler/runtime flags for build and run stages.
type Task struct {
	Limits Limits   `json:"limits"`
	Flags  []string `json:"flags,omitempty"`
}

// Limits defines the resource constraints for a specific task.
type Limits struct {
	WallTimeS    int `json:"wall_time_s"`
	MemoryKb     int `json:"memory_kb"`
	MaxProcesses int `json:"max_processes"`
}

// TestCase represents an individual integration test for the source code.
type TestCase struct {
	Stdin          string `json:"stdin"`
	ExpectedStdout string `json:"expected_stdout"`
}

func Parse(cfg *config.Config, request string) (*Request, error) {
	var req Request
	err := json.Unmarshal([]byte(request), &req)
	if err != nil {
		slog.Error("Error parsing JSON")
	}

	slog.Info(fmt.Sprintf("request_lang: %s", req.Language))

	slog.Debug("begin validation")
	if err := ValidateReq(&req); err != nil {
		slog.Error("Error validating the request", "error", err)
	}
	return &req, nil
}

func ValidateReq(req *Request) error {
	cfg, err := config.LoadConfig("languages.yaml")
	if err != nil {
		slog.Error("error loading languages.yaml while validation")
	}
	slog.Debug("begin lang loop")
	for _, lang := range cfg.Languages {
		if lang.ID == req.Language {
			slog.Info(fmt.Sprintf("language found: %s", lang.ID))

			// Validate Limits
			// WARN: lang.Build is a pointer, while lang.Run is an object
			if lang.Build != nil {
				slog.Debug("begin build validation")
				ValidateLimits(&req.Build, lang.Build)
			}
			slog.Debug("begin run validation")
			ValidateLimits(&req.Run, &lang.Run)

			// Validate flags
			err = ValidateFlags(&req.Build, lang.Build)
			if err != nil {
				return err
			}
			return nil
		}
	}
	return errors.New("language not found in registry. Bad request")
}

func ValidateLimits(task *Task, cfg *config.StepConfig) {
	if task == nil || cfg == nil {
		slog.Error("task/cfg is nil")
		return
	}
	task.Limits.WallTimeS = min(
		task.Limits.WallTimeS, cfg.Limits.WallTimeS,
	)

	task.Limits.MemoryKb = min(
		task.Limits.MemoryKb, cfg.Limits.MemoryKb,
	)

	task.Limits.MaxProcesses = min(
		task.Limits.MaxProcesses, cfg.Limits.MaxProcesses,
	)
}

func ValidateFlags(task *Task, cfg *config.StepConfig) error {
	if len(task.Flags) == 0 {
		slog.Debug("empty flags")
		return nil
	}
	if len(cfg.FlagAllowlist) == 0 {
		slog.Debug("empty config flags")
		return nil
	}

	for _, flag := range task.Flags {
		if !slices.Contains(cfg.FlagAllowlist, flag) {
			return errors.New("non-allowed flag in request")
		}
	}
	return nil
}
