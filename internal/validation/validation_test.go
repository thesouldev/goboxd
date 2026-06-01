package validation

import (
	"strings"
	"testing"

	"github.com/thesouldev/goboxd/internal/config"
	"github.com/thesouldev/goboxd/internal/language"
	"github.com/thesouldev/goboxd/internal/models"
)

func testRegistry() *language.Registry {
	return language.NewRegistry([]config.LanguageEntry{
		{
			ID:                    "python",
			Name:                  "Python 3",
			Type:                  "interpreted",
			SourceExt:             ".py",
			DefaultSourceFilename: "solution.py",
			RunCmd:                []string{"python3", "{source}"},
			DefaultLimits:         config.LimitsConfig{WallTimeS: 5, MemoryKB: 262144, MaxProcesses: 64},
		},
		{
			ID:                      "cpp",
			Name:                    "C++",
			Type:                    "compiled",
			SourceExt:               ".cpp",
			DefaultSourceFilename:   "solution.cpp",
			DefaultArtifactFilename: "solution",
			CompileCmd:              []string{"g++", "-o", "{artifact}", "{source}"},
			RunCmd:                  []string{"./{artifact}"},
			AllowedBuildFlags:       []string{"-O2", "-Wall", "-std=c++17"},
			DefaultLimits:           config.LimitsConfig{WallTimeS: 10, MemoryKB: 524288, MaxProcesses: 100},
		},
	})
}

// --- Filename validation tests ---

func TestValidateFilename_Valid(t *testing.T) {
	valid := []string{
		"solution.py",
		"main.cpp",
		"test_file.go",
		"Solution.java",
		"a",
		"hello_world.py",
		"file123.txt",
	}
	for _, name := range valid {
		t.Run(name, func(t *testing.T) {
			if err := ValidateFilename(name); err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		})
	}
}

func TestValidateFilename_Invalid(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		errMsg string
	}{
		{"empty", "", "must not be empty"},
		{"null byte", "file\x00.py", "null bytes"},
		{"forward slash", "path/file.py", "path separators"},
		{"backslash", "path\\file.py", "path separators"},
		{"dot", ".", "must not be . or .."},
		{"dotdot", "..", "must not be . or .."},
		{"hidden file", ".hidden", "must not start with a dot"},
		{"hidden with ext", ".gitignore", "must not start with a dot"},
		{"too long", strings.Repeat("a", 256), "must not exceed 255"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateFilename(tc.input)
			if err == nil {
				t.Errorf("expected error containing %q, got nil", tc.errMsg)
				return
			}
			if !strings.Contains(err.Error(), tc.errMsg) {
				t.Errorf("expected error containing %q, got: %v", tc.errMsg, err)
			}
		})
	}
}

// --- Request validation tests ---

func TestValidateRunRequest_MissingLanguage(t *testing.T) {
	req := &models.RunRequest{Source: "print(1)"}
	err := ValidateRunRequest(req, testRegistry())
	if err == nil || !strings.Contains(err.Error(), "language is required") {
		t.Errorf("expected 'language is required' error, got: %v", err)
	}
}

func TestValidateRunRequest_UnsupportedLanguage(t *testing.T) {
	req := &models.RunRequest{Language: "rust", Source: "fn main() {}"}
	err := ValidateRunRequest(req, testRegistry())
	if err == nil || !strings.Contains(err.Error(), "unsupported language") {
		t.Errorf("expected 'unsupported language' error, got: %v", err)
	}
}

func TestValidateRunRequest_MissingSource(t *testing.T) {
	req := &models.RunRequest{Language: "python"}
	err := ValidateRunRequest(req, testRegistry())
	if err == nil || !strings.Contains(err.Error(), "source is required") {
		t.Errorf("expected 'source is required' error, got: %v", err)
	}
}

func TestValidateRunRequest_OversizedSource(t *testing.T) {
	req := &models.RunRequest{
		Language: "python",
		Source:   strings.Repeat("x", MaxSourceBytes+1),
	}
	err := ValidateRunRequest(req, testRegistry())
	if err == nil || !strings.Contains(err.Error(), "exceeds maximum size") {
		t.Errorf("expected 'exceeds maximum size' error, got: %v", err)
	}
}

func TestValidateRunRequest_ValidPython(t *testing.T) {
	req := &models.RunRequest{
		Language: "python",
		Source:   "print('hello')",
		Tests:    []models.TestCase{{Stdin: "", ExpectedStdout: "hello"}},
	}
	if err := ValidateRunRequest(req, testRegistry()); err != nil {
		t.Errorf("expected valid request, got: %v", err)
	}
}

func TestValidateRunRequest_ValidCpp(t *testing.T) {
	req := &models.RunRequest{
		Language: "cpp",
		Source:   "#include <iostream>\nint main() { std::cout << 42; }",
		Build:    &models.StepOpts{Flags: []string{"-O2"}},
		Tests:    []models.TestCase{{Stdin: "", ExpectedStdout: "42"}},
	}
	if err := ValidateRunRequest(req, testRegistry()); err != nil {
		t.Errorf("expected valid request, got: %v", err)
	}
}

func TestValidateRunRequest_InvalidBuildFlag(t *testing.T) {
	req := &models.RunRequest{
		Language: "cpp",
		Source:   "int main() {}",
		Build:    &models.StepOpts{Flags: []string{"-O2", "-fsanitize=address"}},
	}
	err := ValidateRunRequest(req, testRegistry())
	if err == nil || !strings.Contains(err.Error(), "flag not allowed") {
		t.Errorf("expected 'flag not allowed' error, got: %v", err)
	}
}

func TestValidateRunRequest_BuildFlagsNotAllowed(t *testing.T) {
	// Python doesn't allow build flags
	req := &models.RunRequest{
		Language: "python",
		Source:   "print(1)",
		Build:    &models.StepOpts{Flags: []string{"-O"}},
	}
	err := ValidateRunRequest(req, testRegistry())
	if err == nil || !strings.Contains(err.Error(), "flags are not allowed") {
		t.Errorf("expected 'flags are not allowed' error, got: %v", err)
	}
}

func TestValidateRunRequest_InvalidFilename(t *testing.T) {
	req := &models.RunRequest{
		Language:       "python",
		Source:         "print(1)",
		SourceFilename: "../etc/passwd",
	}
	err := ValidateRunRequest(req, testRegistry())
	if err == nil || !strings.Contains(err.Error(), "invalid source_filename") {
		t.Errorf("expected filename validation error, got: %v", err)
	}
}

func TestValidateRunRequest_InvalidLimits(t *testing.T) {
	neg := -1
	req := &models.RunRequest{
		Language: "python",
		Source:   "print(1)",
		Run:      &models.StepOpts{Limits: &models.LimitsOpts{WallTimeS: &neg}},
	}
	err := ValidateRunRequest(req, testRegistry())
	if err == nil || !strings.Contains(err.Error(), "must be positive") {
		t.Errorf("expected 'must be positive' error, got: %v", err)
	}
}
