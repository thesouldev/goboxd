package sandbox

import "testing"

func TestFinished(t *testing.T) {
	for exitCode, want := range map[int]bool{0: true, 1: true, 139: true, 137: false, 128: false, -1: false} {
		if got := finished(exitCode); got != want {
			t.Errorf("finished(%d) = %t, want %t", exitCode, got, want)
		}
	}
}
