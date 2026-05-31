package sandbox

import "strings"

func NormalizeOutput(s string) string {
	return strings.TrimSpace(s)
}

func OutputsMatch(expected string, actual string) bool {
	return NormalizeOutput(expected) ==
		NormalizeOutput(actual)
}
