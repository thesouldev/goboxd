// Package validate contains request validation helpers.
package validate

import (
	"fmt"
	"regexp"
	"strings"
)

const MaxFilenameBytes = 128

var filenamePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// Filename checks that name is a safe single path component.
func Filename(name string) error {
	switch {
	case name == "":
		return fmt.Errorf("filename is empty")
	case name == "." || name == "..":
		return fmt.Errorf("filename cannot be %q", name)
	case strings.HasPrefix(name, "."):
		return fmt.Errorf("filename cannot start with a dot")
	case strings.Contains(name, "/") || strings.Contains(name, `\`):
		return fmt.Errorf("filename must be a single path component")
	case len(name) > MaxFilenameBytes:
		return fmt.Errorf("filename exceeds %d bytes", MaxFilenameBytes)
	case !filenamePattern.MatchString(name):
		return fmt.Errorf("filename contains unsupported characters")
	default:
		return nil
	}
}
