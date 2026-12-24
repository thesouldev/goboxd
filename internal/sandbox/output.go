package sandbox

import "bytes"

// cappedBuffer stores up to limit bytes and calls onOverflow when exceeded.
type cappedBuffer struct {
	buffer     bytes.Buffer
	limit      int
	onOverflow func()
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	room := c.limit - c.buffer.Len()
	if len(p) > room {
		c.buffer.Write(p[:room])
		c.onOverflow()
		// Returning an error would stop the copy and block the writer.
		return len(p), nil
	}
	return c.buffer.Write(p)
}
