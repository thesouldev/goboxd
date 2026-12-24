package sandbox

import "testing"

func TestCappedBuffer(t *testing.T) {
	overflows := 0
	c := cappedBuffer{limit: 5, onOverflow: func() { overflows++ }}
	for _, part := range []string{"abc", "de"} {
		if n, err := c.Write([]byte(part)); n != len(part) || err != nil {
			t.Fatalf("Write(%q) = %d, %v", part, n, err)
		}
	}
	if overflows != 0 {
		t.Fatal("output of exactly the limit must be allowed")
	}
	if n, err := c.Write([]byte("fg")); n != 2 || err != nil {
		t.Fatalf("Write past the limit = %d, %v", n, err)
	}
	if overflows != 1 || c.buffer.String() != "abcde" {
		t.Errorf("overflows = %d, kept %q", overflows, c.buffer.String())
	}
}
