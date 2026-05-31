package sandbox

import (
	"os"
	"path/filepath"
)

func WriteSourceFile(
	workspace string,
	filename string,
	content string,
) (string, error) {

	fullPath := filepath.Join(workspace, filename)

	err := os.WriteFile(
		fullPath,
		[]byte(content),
		0644,
	)

	if err != nil {
		return "", err
	}

	return fullPath, nil
}
