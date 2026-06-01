package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMakeJailDir_Unique(t *testing.T) {
	// Use temp dir for testing
	JailBaseDir = t.TempDir()

	dirs := make(map[string]bool)
	for i := 0; i < 100; i++ {
		dir, err := MakeJailDir()
		if err != nil {
			t.Fatalf("MakeJailDir() error = %v", err)
		}
		if dirs[dir] {
			t.Fatalf("duplicate jail dir: %s", dir)
		}
		dirs[dir] = true

		// Verify directory exists
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatalf("jail dir does not exist: %v", err)
		}
		if !info.IsDir() {
			t.Fatal("jail dir is not a directory")
		}
	}
}

func TestMakeJailDir_Format(t *testing.T) {
	JailBaseDir = t.TempDir()

	dir, err := MakeJailDir()
	if err != nil {
		t.Fatalf("MakeJailDir() error = %v", err)
	}

	base := filepath.Base(dir)
	if !strings.HasPrefix(base, "jail_") {
		t.Errorf("jail dir name %q does not start with 'jail_'", base)
	}

	parts := strings.Split(base, "_")
	if len(parts) < 4 {
		t.Errorf("jail dir name %q has fewer than 4 parts", base)
	}
}

func TestCleanupStaleJails(t *testing.T) {
	JailBaseDir = t.TempDir()

	// Create a "stale" directory
	staleDir := filepath.Join(JailBaseDir, "jail_old_1_abcd1234")
	os.MkdirAll(staleDir, 0755)

	// CleanupStaleJails should not panic on fresh dirs
	CleanupStaleJails()

	// Create a fresh directory — should NOT be cleaned
	freshDir := filepath.Join(JailBaseDir, "jail_fresh_2_efgh5678")
	os.MkdirAll(freshDir, 0755)
	CleanupStaleJails()

	if _, err := os.Stat(freshDir); os.IsNotExist(err) {
		t.Error("fresh jail dir should not be cleaned up")
	}
}

func TestMaxOutputBytes(t *testing.T) {
	if MaxOutputBytes != 4*1024*1024 {
		t.Errorf("MaxOutputBytes = %d, want %d", MaxOutputBytes, 4*1024*1024)
	}
}

func TestTruncationMarker(t *testing.T) {
	if TruncationMarker != "[...output truncated]" {
		t.Errorf("TruncationMarker = %q", TruncationMarker)
	}
}
