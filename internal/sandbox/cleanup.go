package sandbox

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CleanupStaleWorkspaces removes old goboxd temp directories.
// This protects against orphaned workspaces after crashes/restarts.
func CleanupStaleWorkspaces(maxAge time.Duration) {
	tempDir := os.TempDir()

	pattern := filepath.Join(tempDir, "goboxd-*")

	matches, err := filepath.Glob(pattern)
	if err != nil {
		log.Printf("[cleanup] failed to scan temp directories: %v", err)
		return
	}

	now := time.Now()
	cleaned := 0

	for _, dir := range matches {
		base := filepath.Base(dir)

		// Extra safety check
		if !strings.HasPrefix(base, "goboxd-") {
			continue
		}

		info, err := os.Stat(dir)
		if err != nil {
			continue
		}

		// Skip non-directories
		if !info.IsDir() {
			continue
		}

		age := now.Sub(info.ModTime())

		// Skip recent directories
		if age < maxAge {
			continue
		}

		err = os.RemoveAll(dir)
		if err != nil {
			log.Printf("[cleanup] failed removing %s: %v", dir, err)
			continue
		}

		cleaned++
		log.Printf("[cleanup] removed stale workspace: %s", dir)
	}

	if cleaned > 0 {
		log.Printf("[cleanup] removed %d stale workspaces", cleaned)
	}
}
