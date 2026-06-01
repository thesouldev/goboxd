package security

import (
	"testing"
)

func TestValidateFilename_Valid(t *testing.T) {
	valid := []string{
		"solution.py",
		"Main.java",
		"solution_v2.cpp",
		"test123.c",
		"A.java",
		"my_file.rs",
		"solution.v",
	}
	for _, name := range valid {
		if err := ValidateFilename(name); err != nil {
			t.Errorf("ValidateFilename(%q) = %v, want nil", name, err)
		}
	}
}

func TestValidateFilename_Invalid(t *testing.T) {
	cases := []struct {
		name string
		desc string
	}{
		{"", "empty"},
		{"../etc/passwd", "path traversal with .."},
		{"/etc/passwd", "absolute path"},
		{".hidden", "leading dot"},
		{"a/b.py", "contains slash"},
		{"a\\b.py", "contains backslash"},
		{"a..b.py", "contains .."},
		{" space.py", "starts with space"},
		{"hello world.py", "contains space"},
		{string(make([]byte, 65)), "too long"},
		{"-flag.py", "starts with dash"},
	}
	for _, tc := range cases {
		if err := ValidateFilename(tc.name); err == nil {
			t.Errorf("ValidateFilename(%q) [%s] = nil, want error", tc.name, tc.desc)
		}
	}
}

func TestValidateFlags_Valid(t *testing.T) {
	allowlist := []string{"-O0", "-O1", "-O2", "-O3", "-Wall", "-Wextra", "-std=*"}

	valid := [][]string{
		{"-O2"},
		{"-Wall", "-Wextra"},
		{"-std=c++17"},
		{"-std=c11"},
		{"-O3", "-Wall", "-std=c++20"},
	}
	for _, flags := range valid {
		if err := ValidateFlags(flags, allowlist); err != nil {
			t.Errorf("ValidateFlags(%v) = %v, want nil", flags, err)
		}
	}
}

func TestValidateFlags_Invalid(t *testing.T) {
	allowlist := []string{"-O0", "-O1", "-O2", "-O3", "-Wall", "-Wextra", "-std=*"}

	invalid := [][]string{
		{"-Ofast"},
		{"-march=native"},
		{"--inject-something"},
		{"-O2", "-evil"},
		{"-std=c++17", "-lm"},
	}
	for _, flags := range invalid {
		if err := ValidateFlags(flags, allowlist); err == nil {
			t.Errorf("ValidateFlags(%v) = nil, want error", flags)
		}
	}
}

func TestValidateFlags_EmptyAllowlist(t *testing.T) {
	if err := ValidateFlags([]string{"-O2"}, nil); err == nil {
		t.Error("ValidateFlags with empty allowlist should reject all flags")
	}
	// Empty flags with empty allowlist is OK
	if err := ValidateFlags(nil, nil); err != nil {
		t.Errorf("ValidateFlags(nil, nil) = %v, want nil", err)
	}
}
