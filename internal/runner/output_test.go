package runner

import (
	"testing"
)

func TestCappedBufferWriteWithinLimit(t *testing.T) {
	var buf cappedBuffer
	buf.max = 100

	data := []byte("hello world")
	n, err := buf.Write(data)

	if err != nil {
		t.Fatalf("Write() returned error: %v", err)
	}

	if n != len(data) {
		t.Errorf("Write() returned %d bytes, want %d", n, len(data))
	}

	if buf.String() != "hello world" {
		t.Errorf("String() = %q, want %q", buf.String(), "hello world")
	}

	if buf.truncated {
		t.Errorf("truncated = true, want false")
	}
}

func TestCappedBufferTruncatesWhenExceedingLimit(t *testing.T) {
	var buf cappedBuffer
	buf.max = 5

	data := []byte("hello world")
	n, err := buf.Write(data)

	if err != nil {
		t.Fatalf("Write() returned error: %v", err)
	}

	if n != len(data) {
		t.Errorf("Write() returned %d bytes, want %d", n, len(data))
	}

	if buf.String() != "hello" {
		t.Errorf("String() = %q, want %q", buf.String(), "hello")
	}

	if !buf.truncated {
		t.Errorf("truncated = false, want true")
	}
}

func TestCappedBufferMultipleWrites(t *testing.T) {
	var buf cappedBuffer
	buf.max = 10

	// First write: 5 bytes
	buf.Write([]byte("hello"))
	if buf.String() != "hello" {
		t.Errorf("After first write: String() = %q, want %q", buf.String(), "hello")
	}
	if buf.truncated {
		t.Errorf("After first write: truncated = true, want false")
	}

	// Second write: 3 bytes (total 8, within limit)
	buf.Write([]byte(" wo"))
	if buf.String() != "hello wo" {
		t.Errorf("After second write: String() = %q, want %q", buf.String(), "hello wo")
	}
	if buf.truncated {
		t.Errorf("After second write: truncated = true, want false")
	}

	// Third write: 5 bytes (total would be 13, but we have room for 2 more)
	buf.Write([]byte("rldxx"))
	if buf.String() != "hello worl" {
		t.Errorf("After third write: String() = %q, want %q", buf.String(), "hello worl")
	}
	if !buf.truncated {
		t.Errorf("After third write: truncated = false, want true")
	}
}

func TestCappedBufferZeroLimit(t *testing.T) {
	var buf cappedBuffer
	buf.max = 0

	data := []byte("hello")
	n, err := buf.Write(data)

	if err != nil {
		t.Fatalf("Write() returned error: %v", err)
	}

	if n != len(data) {
		t.Errorf("Write() returned %d bytes, want %d", n, len(data))
	}

	if buf.String() != "" {
		t.Errorf("String() = %q, want %q", buf.String(), "")
	}

	if !buf.truncated {
		t.Errorf("truncated = false, want true")
	}
}

func TestCappedBufferNegativeLimit(t *testing.T) {
	var buf cappedBuffer
	buf.max = -1

	data := []byte("hello")
	n, err := buf.Write(data)

	if err != nil {
		t.Fatalf("Write() returned error: %v", err)
	}

	if n != len(data) {
		t.Errorf("Write() returned %d bytes, want %d", n, len(data))
	}

	if buf.String() != "" {
		t.Errorf("String() = %q, want %q", buf.String(), "")
	}

	if !buf.truncated {
		t.Errorf("truncated = false, want true")
	}
}

func TestCappedBufferEmptyWrite(t *testing.T) {
	var buf cappedBuffer
	buf.max = 10

	n, err := buf.Write([]byte{})

	if err != nil {
		t.Fatalf("Write() returned error: %v", err)
	}

	if n != 0 {
		t.Errorf("Write() returned %d bytes, want 0", n)
	}

	if buf.String() != "" {
		t.Errorf("String() = %q, want %q", buf.String(), "")
	}

	if buf.truncated {
		t.Errorf("truncated = true, want false")
	}
}

func TestCappedBufferExactLimit(t *testing.T) {
	var buf cappedBuffer
	buf.max = 5

	data := []byte("hello")
	n, err := buf.Write(data)

	if err != nil {
		t.Fatalf("Write() returned error: %v", err)
	}

	if n != len(data) {
		t.Errorf("Write() returned %d bytes, want %d", n, len(data))
	}

	if buf.String() != "hello" {
		t.Errorf("String() = %q, want %q", buf.String(), "hello")
	}

	if buf.truncated {
		t.Errorf("truncated = true, want false")
	}

	// Try to write more
	n2, _ := buf.Write([]byte("!"))
	if n2 != 1 {
		t.Errorf("Second write returned %d bytes, want 1", n2)
	}

	if !buf.truncated {
		t.Errorf("After exceeding limit: truncated = false, want true")
	}
}
