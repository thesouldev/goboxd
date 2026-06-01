package validate

import "testing"

func TestFilenameAcceptsSafeNames(t *testing.T) {
	validNames := []string{
		"main.py",
		"main.cpp",
		"answer-1.cpp",
		"run_output",
		"a.b-c_d",
	}

	for _, name := range validNames {
		if err := Filename(name); err != nil {
			t.Fatalf("Filename(%q) returned error: %v", name, err)
		}
	}
}

func TestFilenameRejectsUnsafeNames(t *testing.T) {
	invalidNames := []string{
		"",
		".",
		"..",
		".hidden",
		"../main.py",
		"dir/main.py",
		`dir\main.py`,
		"main py",
		"main.cpp;",
	}

	for _, name := range invalidNames {
		if err := Filename(name); err == nil {
			t.Fatalf("Filename(%q) returned nil error", name)
		}
	}
}

func TestFilenameRejectsLongNames(t *testing.T) {
	name := make([]byte, MaxFilenameBytes+1)
	for i := range name {
		name[i] = 'a'
	}

	if err := Filename(string(name)); err == nil {
		t.Fatalf("Filename accepted a name longer than %d bytes", MaxFilenameBytes)
	}
}
