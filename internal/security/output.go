package security

const MaxOutputBytes = 64 * 1024

func TruncateOutput(s string) string {
	if len(s) <= MaxOutputBytes {
		return s
	}

	return s[:MaxOutputBytes] +
		"\n[OUTPUT TRUNCATED]"
}
