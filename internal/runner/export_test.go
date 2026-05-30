// Package runner orchestrates test execution. This file exports internal
// functions for use in external test packages.
package runner

import "github.com/thesouldev/goboxd/internal/sandbox"

// ClassifyForTest exports the internal classify function for unit testing.
func ClassifyForTest(res sandbox.Result, expected string) string {
	return classify(res, expected)
}
