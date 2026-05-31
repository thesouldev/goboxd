package util

import (
	"os"
	"path/filepath"
)

// GetProjectRoot traverses up the directory tree to find the project root containing go.mod
func GetProjectRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			// reached the root of the filesystem without finding go.mod
			break
		}
		dir = parent
	}

	return "."
}
