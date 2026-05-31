package sandbox

import "io"

type LimitedWriter struct {
	W io.Writer
	N int
}

func (lw *LimitedWriter) Write(p []byte) (int, error) {

	if len(p) > lw.N {
		p = p[:lw.N]
	}

	n, err := lw.W.Write(p)

	lw.N -= n

	if lw.N <= 0 {
		return n, io.EOF
	}

	return n, err
}
