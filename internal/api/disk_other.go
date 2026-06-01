//go:build !linux

package api

func diskFreeBytes(path string) (uint64, error) {
	return 0, nil
}
