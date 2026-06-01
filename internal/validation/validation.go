// Package validation provides request validation for the goboxd API.
// It enforces security constraints like filename safety, source size limits,
// and flag allow-lists.
package validation

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/thesouldev/goboxd/internal/language"
	"github.com/thesouldev/goboxd/internal/models"
)

const (
	// MaxSourceBytes is the maximum allowed source code size (256 KiB).
	MaxSourceBytes = 256 * 1024
)

// ValidateRunRequest validates a RunRequest against the language registry
// and security constraints. Returns a user-facing error message if invalid.
func ValidateRunRequest(req *models.RunRequest, registry *language.Registry) error {
	// Language is required and must exist in the registry.
	if req.Language == "" {
		return fmt.Errorf("language is required")
	}
	lang, ok := registry.Get(req.Language)
	if !ok {
		return fmt.Errorf("unsupported language: %s", req.Language)
	}

	// Source is required and must be valid UTF-8 within size limits.
	if req.Source == "" {
		return fmt.Errorf("source is required")
	}
	if len(req.Source) > MaxSourceBytes {
		return fmt.Errorf("source exceeds maximum size of %d bytes", MaxSourceBytes)
	}
	if !utf8.ValidString(req.Source) {
		return fmt.Errorf("source must be valid UTF-8")
	}

	// Validate filenames if provided.
	if req.SourceFilename != "" {
		if err := ValidateFilename(req.SourceFilename); err != nil {
			return fmt.Errorf("invalid source_filename: %w", err)
		}
	}
	if req.ArtifactFilename != "" {
		if err := ValidateFilename(req.ArtifactFilename); err != nil {
			return fmt.Errorf("invalid artifact_filename: %w", err)
		}
	}

	// Validate build flags against the language allow-list.
	if req.Build != nil && len(req.Build.Flags) > 0 {
		if err := validateFlags(req.Build.Flags, lang.AllowedBuildFlags, "build"); err != nil {
			return err
		}
	}

	// Validate run flags against the language allow-list.
	if req.Run != nil && len(req.Run.Flags) > 0 {
		if err := validateFlags(req.Run.Flags, lang.AllowedRunFlags, "run"); err != nil {
			return err
		}
	}

	// Validate limits if provided.
	if req.Build != nil && req.Build.Limits != nil {
		if err := validateLimits(req.Build.Limits); err != nil {
			return fmt.Errorf("invalid build limits: %w", err)
		}
	}
	if req.Run != nil && req.Run.Limits != nil {
		if err := validateLimits(req.Run.Limits); err != nil {
			return fmt.Errorf("invalid run limits: %w", err)
		}
	}

	return nil
}

// ValidateFilename checks that a filename is safe for use in a sandbox.
// It rejects path separators, leading dots, null bytes, and empty strings.
func ValidateFilename(name string) error {
	if name == "" {
		return fmt.Errorf("filename must not be empty")
	}

	// Reject null bytes.
	if strings.ContainsRune(name, 0) {
		return fmt.Errorf("filename must not contain null bytes")
	}

	// Must be a single path component — no separators.
	if strings.ContainsAny(name, "/\\") {
		return fmt.Errorf("filename must not contain path separators")
	}

	// Reject . and .. explicitly.
	if name == "." || name == ".." {
		return fmt.Errorf("filename must not be . or ..")
	}

	// Reject leading dots (hidden files).
	if strings.HasPrefix(name, ".") {
		return fmt.Errorf("filename must not start with a dot")
	}

	// Verify the filename is the same after cleaning — catches
	// edge cases like trailing spaces, etc.
	cleaned := filepath.Base(filepath.Clean(name))
	if cleaned != name {
		return fmt.Errorf("filename contains invalid characters")
	}

	// Reject excessively long filenames.
	if len(name) > 255 {
		return fmt.Errorf("filename must not exceed 255 characters")
	}

	return nil
}

// validateFlags checks that all provided flags appear in the allow-list.
func validateFlags(flags, allowed []string, step string) error {
	if len(allowed) == 0 && len(flags) > 0 {
		return fmt.Errorf("%s flags are not allowed for this language", step)
	}

	allowSet := make(map[string]bool, len(allowed))
	for _, f := range allowed {
		allowSet[f] = true
	}

	for _, f := range flags {
		if !allowSet[f] {
			return fmt.Errorf("%s flag not allowed: %s", step, f)
		}
	}
	return nil
}

// validateLimits checks that limit values are positive when set.
func validateLimits(limits *models.LimitsOpts) error {
	if limits.WallTimeS != nil && *limits.WallTimeS <= 0 {
		return fmt.Errorf("wall_time_s must be positive")
	}
	if limits.MemoryKB != nil && *limits.MemoryKB <= 0 {
		return fmt.Errorf("memory_kb must be positive")
	}
	if limits.MaxProcesses != nil && *limits.MaxProcesses <= 0 {
		return fmt.Errorf("max_processes must be positive")
	}
	return nil
}
