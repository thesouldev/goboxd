package judge

import "strings"

const (
	StatusAccepted                 = "accepted"
	StatusWrongOutput              = "wrong_output"
	StatusOutputWhitespaceMismatch = "output_whitespace_mismatch"
)

func Compare(actual, expected string) string {
	if actual == expected {
		return StatusAccepted
	}
	if strings.TrimSpace(actual) == strings.TrimSpace(expected) {
		return StatusOutputWhitespaceMismatch
	}
	return StatusWrongOutput
}
