package validation

import (
	"errors"
	"strings"

	"github.com/aditya-191005/goboxd/internal/models"
)

func ValidateRunRequest(req *models.RunRequest) error {

	if req.Language == "" {
		return errors.New("language is required")
	}

	if req.Source == "" {
		return errors.New("source is required")
	}

	if len(req.Tests) == 0 {
		return errors.New("at least one test is required")
	}

	if err := validateFilename(req.SourceFilename); err != nil {
		return err
	}

	if err := validateFilename(req.ArtifactFilename); err != nil {
		return err
	}

	// Validate Build/Compile Flags
	if req.Build != nil && len(req.Build.Flags) > 0 {
		if err := validateFlags(req.Build.Flags, true); err != nil {
			return err
		}
	}

	// Validate Run/Execution Flags
	if req.Run != nil && len(req.Run.Flags) > 0 {
		if err := validateFlags(req.Run.Flags, false); err != nil {
			return err
		}
	}

	return nil
}

func validateFilename(name string) error {

	if name == "" {
		return nil
	}

	if strings.Contains(name, "/") ||
		strings.Contains(name, "\\") {
		return errors.New("filename must be a single path component")
	}

	if strings.HasPrefix(name, ".") {
		return errors.New("filename cannot start with dot")
	}

	return nil
}

func validateFlags(flags []string, isCompile bool) error {
	for _, flag := range flags {
		if isCompile {
			if matchesCompileFlag(flag) {
				continue
			}
			return errors.New("forbidden compile flag: " + flag)
		} else {
			if matchesRuntimeFlag(flag) {
				continue
			}
			return errors.New("forbidden runtime flag: " + flag)
		}
	}
	return nil
}

func matchesCompileFlag(flag string) bool {
	switch flag {
	case "-O", "-O0", "-O1", "-O2", "-O3", "-Ofast", "-Os", "-g", "-Wall", "-Wextra", "-Werror", "-w", "-lm", "-pthread", "-pipe":
		return true
	}
	if strings.HasPrefix(flag, "-std=") {
		std := flag[5:]
		switch std {
		case "c++11", "c++14", "c++17", "c++20", "c++2a", "c++2b", "c11", "c17", "c99":
			return true
		}
	}
	if strings.HasPrefix(flag, "-D") {
		def := flag[2:]
		if len(def) > 0 && isAlphanumericOrUnderscore(def) {
			return true
		}
	}
	return false
}

func matchesRuntimeFlag(flag string) bool {
	if strings.Contains(flag, "..") {
		return false
	}
	for _, char := range flag {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '-' || char == '_' || char == '.' || char == '/') {
			return false
		}
	}
	return true
}

func isAlphanumericOrUnderscore(s string) bool {
	for _, char := range s {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '_') {
			return false
		}
	}
	return true
}
