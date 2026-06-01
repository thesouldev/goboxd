package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"goboxd/internal/validate"
)

const WorkspacePrefix = "run-"

// Workspace is a unique temporary directory for one /run request.
type Workspace struct {
	Dir string
}

// NewWorkspace creates a unique workspace under root.
func NewWorkspace(root string) (*Workspace, error) {
	if strings.TrimSpace(root) == "" {
		return nil, fmt.Errorf("workspace root is required")
	}

	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, fmt.Errorf("create workspace root: %w", err)
	}

	dir, err := os.MkdirTemp(root, WorkspacePrefix)
	if err != nil {
		return nil, fmt.Errorf("create workspace: %w", err)
	}

	return &Workspace{Dir: dir}, nil
}

// Path returns the absolute path for a validated filename inside the workspace.
func (w *Workspace) Path(filename string) (string, error) {
	if w == nil || w.Dir == "" {
		return "", fmt.Errorf("workspace is not initialized")
	}

	if err := validate.Filename(filename); err != nil {
		return "", err
	}

	path := filepath.Join(w.Dir, filename)
	rel, err := filepath.Rel(w.Dir, path)
	if err != nil {
		return "", fmt.Errorf("resolve workspace path: %w", err)
	}
	if rel == "." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || rel == ".." || filepath.IsAbs(rel) {
		return "", fmt.Errorf("filename escapes workspace")
	}

	return path, nil
}

// WriteSource writes the submitted source file into the workspace.
func (w *Workspace) WriteSource(filename, source string) (string, error) {
	path, err := w.Path(filename)
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		return "", fmt.Errorf("write source file: %w", err)
	}

	return path, nil
}

// Cleanup removes the workspace directory.
func (w *Workspace) Cleanup() error {
	if w == nil || w.Dir == "" {
		return nil
	}

	if err := os.RemoveAll(w.Dir); err != nil {
		return fmt.Errorf("remove workspace: %w", err)
	}

	return nil
}
