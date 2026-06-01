package api

import "testing"

func TestValidateFilename(t *testing.T) {
	good := []string{"solution.cpp", "main_1.c", "A-1.txt"}
	for _, name := range good {
		if err := validateFilename(name); err != nil {
			t.Fatalf("expected %s to be valid: %v", name, err)
		}
	}

	bad := []string{"", "../a", "a/b", "a\\b", "a\x00b", ".hidden"}
	for _, name := range bad {
		if err := validateFilename(name); err == nil {
			t.Fatalf("expected %s to be invalid", name)
		}
	}
}

func TestFlagAllowed(t *testing.T) {
	allow := []string{"-O2", "-std=*"}
	if !flagAllowed("-std=gnu++17", allow) {
		t.Fatalf("expected wildcard to match")
	}
	if flagAllowed("-fplugin=evil", allow) {
		t.Fatalf("expected disallowed flag")
	}
}
