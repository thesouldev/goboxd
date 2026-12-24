package sandbox

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

const (
	// Each workspace uses two dedicated host UIDs, for root and for the
	// unprivileged user of the sandbox. The range is below 65536 for
	// compatibility with pod user namespaces.
	firstHostID   = 20000
	hostIDPairs   = 20000
	workspaceSize = 64 << 20
	workspaceOpts = "size=64m,nr_inodes=16384,mode=0755"
)

type workspace struct {
	path   string
	hostID int
}

func (w *workspace) workDir() string    { return filepath.Join(w.path, "work") }
func (w *workspace) privateDir() string { return filepath.Join(w.path, "private") }

// NewWorkspace creates a size-limited tmpfs that contains the files.
func (r *Runsc) NewWorkspace(files, private []File) (Workspace, error) {
	n := r.nextID.Add(1)
	w := &workspace{
		path:   filepath.Join(runDir, fmt.Sprintf("workspace-%d", n)),
		hostID: firstHostID + 2*int(n%hostIDPairs),
	}
	if err := w.create(files, private); err != nil {
		_ = w.Close()
		return nil, fmt.Errorf("create workspace: %w", err)
	}
	return w, nil
}

func (w *workspace) create(files, private []File) error {
	if err := os.Mkdir(w.path, 0o711); err != nil { //nolint:gosec
		return err
	}
	if err := syscall.Mount("tmpfs", w.path, "tmpfs", syscall.MS_NOSUID|syscall.MS_NODEV, workspaceOpts); err != nil {
		return err
	}
	if err := writeFiles(w.workDir(), files, w.hostID+1); err != nil {
		return err
	}
	return writeFiles(w.privateDir(), private, w.hostID)
}

// writeFiles must complete before untrusted code has access to dir, because it
// follows symbolic links.
func writeFiles(dir string, files []File, owner int) error {
	if err := os.Mkdir(dir, 0o700); err != nil {
		return err
	}
	for _, file := range files {
		if !filepath.IsLocal(file.Name) {
			return fmt.Errorf("file name %q leaves the workspace", file.Name)
		}
		target := filepath.Join(dir, file.Name)
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(target, file.Content, 0o600); err != nil {
			return err
		}
	}
	var paths []string
	err := filepath.WalkDir(dir, func(path string, _ fs.DirEntry, err error) error {
		paths = append(paths, path)
		return err
	})
	if err != nil {
		return err
	}
	// Ownership changes bottom-up, because a directory is not accessible to this
	// process after its owner has changed.
	for i := len(paths) - 1; i >= 0; i-- {
		if err := os.Lchown(paths[i], owner, owner); err != nil {
			return err
		}
	}
	return nil
}

// Close unmounts the tmpfs. The cost is independent of the number of files
// created by untrusted code.
func (w *workspace) Close() error {
	if err := syscall.Unmount(w.path, syscall.MNT_DETACH); err != nil && err != syscall.EINVAL && err != syscall.ENOENT {
		return err
	}
	return syscall.Rmdir(w.path)
}
