package sandbox

import (
	"os"
)

func CreateWorkspace() (string, error) {
	base := os.Getenv("GOBOXD_WORKSPACE")
	if base == "" {
		base = os.TempDir()
	}

	err := os.MkdirAll(base, 0777)
	if err != nil {
		return "", err
	}
	return os.MkdirTemp(base, "goboxd-*")
}

func CleanupWorkspace(workspace string) {
	_ = os.RemoveAll(workspace)
}
