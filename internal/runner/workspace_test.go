package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewWorkspaceCreatesUniqueDirectories(t *testing.T) {
	root := t.TempDir()

	first, err := NewWorkspace(root)
	if err != nil {
		t.Fatalf("NewWorkspace first returned error: %v", err)
	}
	defer first.Cleanup()

	second, err := NewWorkspace(root)
	if err != nil {
		t.Fatalf("NewWorkspace second returned error: %v", err)
	}
	defer second.Cleanup()

	if first.Dir == second.Dir {
		t.Fatal("NewWorkspace returned duplicate directories")
	}

	for _, dir := range []string{first.Dir, second.Dir} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatalf("workspace directory %q does not exist: %v", dir, err)
		}
		if !info.IsDir() {
			t.Fatalf("workspace path %q is not a directory", dir)
		}
		if filepath.Dir(dir) != root {
			t.Fatalf("workspace %q was not created directly under root %q", dir, root)
		}
		if !strings.HasPrefix(filepath.Base(dir), WorkspacePrefix) {
			t.Fatalf("workspace %q does not use prefix %q", dir, WorkspacePrefix)
		}
	}
}

func TestWorkspaceWriteSourceWritesInsideWorkspace(t *testing.T) {
	root := t.TempDir()
	workspace, err := NewWorkspace(root)
	if err != nil {
		t.Fatalf("NewWorkspace returned error: %v", err)
	}
	defer workspace.Cleanup()

	path, err := workspace.WriteSource("main.py", "print(1)\n")
	if err != nil {
		t.Fatalf("WriteSource returned error: %v", err)
	}

	if filepath.Dir(path) != workspace.Dir {
		t.Fatalf("source path %q is not directly inside workspace %q", path, workspace.Dir)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}
	if string(data) != "print(1)\n" {
		t.Fatalf("source contents = %q, want %q", string(data), "print(1)\n")
	}
}

func TestWorkspacePathRejectsUnsafeFilenames(t *testing.T) {
	root := t.TempDir()
	workspace, err := NewWorkspace(root)
	if err != nil {
		t.Fatalf("NewWorkspace returned error: %v", err)
	}
	defer workspace.Cleanup()

	unsafeNames := []string{
		"",
		".hidden",
		"../main.py",
		"dir/main.py",
		`dir\main.py`,
	}

	for _, name := range unsafeNames {
		if _, err := workspace.Path(name); err == nil {
			t.Fatalf("Path(%q) returned nil error", name)
		}
	}
}

func TestWorkspaceCleanupRemovesDirectory(t *testing.T) {
	root := t.TempDir()
	workspace, err := NewWorkspace(root)
	if err != nil {
		t.Fatalf("NewWorkspace returned error: %v", err)
	}

	dir := workspace.Dir
	if err := workspace.Cleanup(); err != nil {
		t.Fatalf("Cleanup returned error: %v", err)
	}

	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("workspace directory still exists or stat failed unexpectedly: %v", err)
	}
}
