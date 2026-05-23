package sandbox

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type Workspace struct {
	Dir string
}

func NewWorkspace(filename string, source string) (*Workspace, error) {
	id := uuid.New().String()

	dir := filepath.Join("/tmp", "goboxd-"+id)

	err := os.MkdirAll(dir, 0755)
	if err != nil {
		return nil, err
	}

	filePath := filepath.Join(dir, filename)

	err = os.WriteFile(filePath, []byte(source), 0644)
	if err != nil {
		return nil, err
	}

	fmt.Println("workspace created:", dir)

	return &Workspace{
		Dir: dir,
	}, nil
}

func (w *Workspace) Cleanup() {
	fmt.Println("cleaning workspace:", w.Dir)
	os.RemoveAll(w.Dir)
}
