package sandbox

import "github.com/thesouldev/goboxd/internal/config"

// MergeWithCap merges per-request limit overrides into language defaults.
// The client can only tighten (lower) limits, not loosen them above defaults.
// Security fix #4 (partial): per-request limits are bounded by language defaults.
func MergeWithCap(langDefaults, override config.Limits) config.Limits {
	return langDefaults.Merge(override)
}
