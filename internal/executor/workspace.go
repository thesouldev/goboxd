package executor

import (
	"os"
	"path/filepath"
)

type Workspace struct {
	Dir string
}

func NewWorkspace(uid, gid int) (*Workspace, error) {
	dir, err := os.MkdirTemp("", "goboxd-*")
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	if err := os.Chown(dir, uid, gid); err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	return &Workspace{Dir: dir}, nil
}

func (w *Workspace) Close() {
	_ = os.RemoveAll(w.Dir)
}

func (w *Workspace) WriteSource(filename, content string) error {
	path := filepath.Join(w.Dir, filename)
	return os.WriteFile(path, []byte(content), 0644)
}
