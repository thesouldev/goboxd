package uid

import "testing"

func TestNextRange(t *testing.T) {
	for i := 0; i < 5; i++ {
		uid, gid := Next()
		if uid < 100000 || uid >= 200000 {
			t.Fatalf("uid out of range: %d", uid)
		}
		if gid < 100000 || gid >= 200000 {
			t.Fatalf("gid out of range: %d", gid)
		}
	}
}
