package validate

import "testing"

func TestCXXBuildFlagsAcceptsAllowList(t *testing.T) {
	flags := []string{
		"-O0",
		"-O1",
		"-O2",
		"-O3",
		"-Wall",
		"-Wextra",
		"-std=c++17",
		"-std=c++20",
	}

	if err := CXXBuildFlags(flags); err != nil {
		t.Fatalf("CXXBuildFlags returned error: %v", err)
	}
}

func TestCXXBuildFlagsRejectsDisallowedFlag(t *testing.T) {
	flags := []string{"-O2", "-include", "/tmp/hook.hpp"}

	if err := CXXBuildFlags(flags); err == nil {
		t.Fatal("CXXBuildFlags accepted a disallowed flag")
	}
}

func TestLimitOverridesAcceptsNilAndInRangeValues(t *testing.T) {
	wallTimeMS := 3000
	memoryKB := 128 * 1024
	maxProcesses := 64

	if err := LimitOverrides(nil, nil, nil); err != nil {
		t.Fatalf("LimitOverrides nil values returned error: %v", err)
	}

	if err := LimitOverrides(&wallTimeMS, &memoryKB, &maxProcesses); err != nil {
		t.Fatalf("LimitOverrides in-range values returned error: %v", err)
	}
}

func TestLimitOverridesRejectsOutOfRangeValues(t *testing.T) {
	tests := []struct {
		name         string
		wallTimeMS   *int
		memoryKB     *int
		maxProcesses *int
	}{
		{name: "zero wall time", wallTimeMS: intPtr(0)},
		{name: "large wall time", wallTimeMS: intPtr(MaxWallTimeMS + 1)},
		{name: "small memory", memoryKB: intPtr(MinMemoryKB - 1)},
		{name: "large memory", memoryKB: intPtr(MaxMemoryKB + 1)},
		{name: "zero processes", maxProcesses: intPtr(0)},
		{name: "large processes", maxProcesses: intPtr(MaxMaxProcesses + 1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := LimitOverrides(tt.wallTimeMS, tt.memoryKB, tt.maxProcesses); err == nil {
				t.Fatal("LimitOverrides accepted out-of-range values")
			}
		})
	}
}

func intPtr(value int) *int {
	return &value
}
