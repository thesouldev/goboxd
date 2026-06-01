package security

import (
	"fmt"
	"regexp"
	"strings"
)

// MaxFilenameLength is the maximum allowed filename length.
const MaxFilenameLength = 64

// filenameRegex validates filenames: starts with alphanumeric or underscore,
// followed by alphanumeric, underscore, or dot characters.
var filenameRegex = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.]*$`)

// ValidateFilename checks that a filename is safe.
// HOLE 1: Path traversal prevention.
func ValidateFilename(name string) error {
	if name == "" {
		return fmt.Errorf("filename is empty")
	}
	if len(name) > MaxFilenameLength {
		return fmt.Errorf("filename exceeds %d characters", MaxFilenameLength)
	}
	if strings.Contains(name, "/") {
		return fmt.Errorf("filename contains path separator")
	}
	if strings.Contains(name, "\\") {
		return fmt.Errorf("filename contains backslash")
	}
	if strings.Contains(name, "..") {
		return fmt.Errorf("filename contains '..'")
	}
	if strings.HasPrefix(name, ".") {
		return fmt.Errorf("filename starts with '.'")
	}
	if !filenameRegex.MatchString(name) {
		return fmt.Errorf("filename contains invalid characters")
	}
	return nil
}

// ValidateFlags checks that all flags are in the allowlist.
// HOLE 3: Compiler-flag injection prevention.
func ValidateFlags(flags []string, allowlist []string) error {
	if len(allowlist) == 0 && len(flags) > 0 {
		return fmt.Errorf("no flags allowed for this language")
	}
	for _, flag := range flags {
		if !matchesAllowlist(flag, allowlist) {
			return fmt.Errorf("disallowed flag: %s", flag)
		}
	}
	return nil
}

// matchesAllowlist checks if a flag matches any pattern in the allowlist.
// Supports glob-style wildcards with '*' at the end.
func matchesAllowlist(flag string, allowlist []string) bool {
	for _, pattern := range allowlist {
		if matchGlob(pattern, flag) {
			return true
		}
	}
	return false
}

// matchGlob performs simple glob matching where '*' matches any suffix.
func matchGlob(pattern, value string) bool {
	if !strings.Contains(pattern, "*") {
		return pattern == value
	}
	// Split on '*' — we only support trailing wildcards like "-std=*"
	prefix := strings.TrimSuffix(pattern, "*")
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(value, prefix)
	}
	// For patterns with * in the middle, do a simple prefix+suffix match
	parts := strings.SplitN(pattern, "*", 2)
	return strings.HasPrefix(value, parts[0]) && strings.HasSuffix(value, parts[1])
}
