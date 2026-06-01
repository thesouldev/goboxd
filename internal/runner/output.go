package runner

import "bytes"

type cappedBuffer struct {
	max       int64
	buf       bytes.Buffer
	truncated bool
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	written := len(p)
	if b.max <= 0 {
		if written > 0 {
			b.truncated = true
		}
		return written, nil
	}

	remaining := b.max - int64(b.buf.Len())
	if remaining > 0 {
		if int64(len(p)) > remaining {
			b.truncated = true
			p = p[:remaining]
		}
		_, _ = b.buf.Write(p)
	} else if written > 0 {
		b.truncated = true
	}

	return written, nil
}

func (b *cappedBuffer) String() string {
	return b.buf.String()
}
