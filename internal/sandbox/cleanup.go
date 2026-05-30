package sandbox

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

// SweepOrphans removes any subdirectories under jailDir that are older than
// maxAge. Call this at daemon startup to clean up directories left behind by
// previous processes that crashed before cleanup.
// Security fix #7: stale jail directory cleanup.
func SweepOrphans(jailDir string, maxAge time.Duration) {
	entries, err := os.ReadDir(jailDir)
	if err != nil {
		if os.IsNotExist(err) {
			return // nothing to sweep
		}
		log.Printf("[cleanup] cannot read jail dir %s: %v", jailDir, err)
		return
	}
	cutoff := time.Now().Add(-maxAge)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			path := filepath.Join(jailDir, e.Name())
			if err := os.RemoveAll(path); err != nil {
				log.Printf("[cleanup] failed to remove orphan %s: %v", path, err)
			} else {
				log.Printf("[cleanup] removed orphan dir %s (age %s)", path, time.Since(info.ModTime()).Round(time.Second))
			}
		}
	}
}

// EnsureJailDir creates jailDir if it does not exist.
func EnsureJailDir(jailDir string) error {
	if err := os.MkdirAll(jailDir, 0o700); err != nil {
		return fmt.Errorf("creating jail dir %s: %w", jailDir, err)
	}
	return nil
}
