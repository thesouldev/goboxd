package validate

import "fmt"

const (
	MinWallTimeMS   = 1
	MaxWallTimeMS   = 30_000
	MinMemoryKB     = 1024
	MaxMemoryKB     = 1024 * 1024
	MinMaxProcesses = 1
	MaxMaxProcesses = 256
)

var allowedCXXBuildFlags = map[string]struct{}{
	"-O0":        {},
	"-O1":        {},
	"-O2":        {},
	"-O3":        {},
	"-Wall":      {},
	"-Wextra":    {},
	"-std=c++17": {},
	"-std=c++20": {},
}

// Flags checks flags against the provided allow-list.
func Flags(flags, allowList []string) error {
	allowed := make(map[string]struct{}, len(allowList))
	for _, flag := range allowList {
		allowed[flag] = struct{}{}
	}

	for _, flag := range flags {
		if _, ok := allowed[flag]; !ok {
			return fmt.Errorf("flag %q is not allowed", flag)
		}
	}

	return nil
}

// CXXBuildFlags checks C++ build flags against the Stage 1 allow-list.
func CXXBuildFlags(flags []string) error {
	allowList := make([]string, 0, len(allowedCXXBuildFlags))
	for flag := range allowedCXXBuildFlags {
		allowList = append(allowList, flag)
	}

	if err := Flags(flags, allowList); err != nil {
		return fmt.Errorf("build %w", err)
	}

	return nil
}

// LimitOverrides checks optional resource limit overrides.
func LimitOverrides(wallTimeMS, memoryKB, maxProcesses *int) error {
	if wallTimeMS != nil && (*wallTimeMS < MinWallTimeMS || *wallTimeMS > MaxWallTimeMS) {
		return fmt.Errorf("wall_time_ms must be between %d and %d", MinWallTimeMS, MaxWallTimeMS)
	}

	if memoryKB != nil && (*memoryKB < MinMemoryKB || *memoryKB > MaxMemoryKB) {
		return fmt.Errorf("memory_kb must be between %d and %d", MinMemoryKB, MaxMemoryKB)
	}

	if maxProcesses != nil && (*maxProcesses < MinMaxProcesses || *maxProcesses > MaxMaxProcesses) {
		return fmt.Errorf("max_processes must be between %d and %d", MinMaxProcesses, MaxMaxProcesses)
	}

	return nil
}
