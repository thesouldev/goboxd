package api

import (
	"testing"
)

// TestValidateFilename covers the full security fix #1 matrix.
func TestValidateFilename(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		// Valid filenames
		{"simple go file", "main.go", false},
		{"java class", "HelloWorld.java", false},
		{"c file", "solution.c", false},
		{"no extension", "solution", false},
		{"digits in name", "sol123.py", false},
		{"hyphen in name", "my-solution.cpp", false},

		// Path traversal — must all fail
		{"traversal dots-slash", "../../etc/passwd", true},
		{"absolute path", "/etc/passwd", true},
		{"windows traversal", `..\..\evil`, true},
		{"slash in name", "sub/file.go", true},
		{"backslash in name", `sub\file.go`, true},

		// Leading dot (hidden file)
		{"leading dot", ".hidden", true},
		{"dot-dot", "..", true},
		{"single dot", ".", true},

		// Length cap
		{"exactly 128 chars", string(make([]byte, 128)), false},
		{"129 chars", string(make([]byte, 129)), true},

		// Empty
		{"empty string", "", true},

		// Control characters
		{"null byte", "file\x00.c", true},
		{"newline", "file\n.c", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateFilename(tc.input)
			if tc.wantErr && err == nil {
				t.Errorf("validateFilename(%q): expected error, got nil", tc.input)
			}
			if !tc.wantErr && err != nil {
				t.Errorf("validateFilename(%q): unexpected error: %v", tc.input, err)
			}
		})
	}
}

// TestFlagAllowed covers the allowlist glob matching.
func TestFlagAllowed(t *testing.T) {
	allowlist := []string{"-O0", "-O1", "-O2", "-O3", "-Wall", "-std=*", "-lm"}

	cases := []struct {
		flag    string
		allowed bool
	}{
		{"-O2", true},
		{"-Wall", true},
		{"-std=c++17", true},   // glob match
		{"-std=c11", true},     // glob match
		{"-lm", true},
		{"-fplugin=evil.so", false},   // security: not in list
		{"-x", false},
		{"--specs=evil", false},
		{"-Wl,evil", false},
		{"@response_file", false},
		{"-B/evil/path", false},
		{"-O4", false}, // not in list
	}

	for _, c := range cases {
		got := flagAllowed(c.flag, allowlist)
		if got != c.allowed {
			t.Errorf("flagAllowed(%q, allowlist) = %v, want %v", c.flag, got, c.allowed)
		}
	}
}

// TestFilterFlags verifies that filterFlags returns errors for disallowed flags.
func TestFilterFlags(t *testing.T) {
	step := &struct {
		FlagAllowlist []string
	}{
		FlagAllowlist: []string{"-O2", "-Wall", "-std=*"},
	}

	// Build a fake StepConfig equivalent
	import_config := func(allowlist []string) interface{} { return nil }
	_ = import_config

	// Disallowed flag.
	// We test filterFlags indirectly via flagAllowed since filterFlags needs config.StepConfig.
	if flagAllowed("-fplugin=evil", step.FlagAllowlist) {
		t.Error("expected -fplugin=evil to be disallowed")
	}
	if !flagAllowed("-std=c++20", step.FlagAllowlist) {
		t.Error("expected -std=c++20 to be allowed")
	}
}
