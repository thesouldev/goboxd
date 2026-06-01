package security

import (
	"strings"
	"testing"

	"github.com/BriefJarl/goboxd-sandbox/internal/config"
)

func loadRegistry(t *testing.T) *config.Registry {
	registry, err := config.LoadRegistry("../../configs/languages.yaml")
	if err != nil {
		t.Fatalf("failed to load registry: %v", err)
	}
	return registry
}

func TestValidateRunRequestValid(t *testing.T) {
	registry := loadRegistry(t)

	req := &RunRequest{
		Language: "py3",
		Source:   "print('hello')",
		Tests: []TestCase{
			{
				Stdin:          "",
				ExpectedStdout: "hello",
			},
		},
	}

	err := ValidateRunRequest(req, registry)

	if err != nil {
		t.Fatalf("expected valid request, got %v", err)
	}
}

func TestValidateRunRequestEmptySource(t *testing.T) {
	registry := loadRegistry(t)

	req := &RunRequest{
		Language: "py3",
		Source:   "",
		Tests: []TestCase{
			{
				ExpectedStdout: "hello",
			},
		},
	}

	err := ValidateRunRequest(req, registry)

	if err == nil {
		t.Fatal("expected error for empty source")
	}
}

func TestValidateRunRequestBadLanguage(t *testing.T) {
	registry := loadRegistry(t)

	req := &RunRequest{
		Language: "java999",
		Source:   "print('hello')",
		Tests: []TestCase{
			{
				ExpectedStdout: "hello",
			},
		},
	}

	err := ValidateRunRequest(req, registry)

	if err == nil {
		t.Fatal("expected unsupported language error")
	}
}

func TestValidateRunRequestOversizeSource(t *testing.T) {
	registry := loadRegistry(t)

	req := &RunRequest{
		Language: "py3",
		Source:   strings.Repeat("a", MaxSourceSize+1),
		Tests: []TestCase{
			{
				ExpectedStdout: "hello",
			},
		},
	}

	err := ValidateRunRequest(req, registry)

	if err == nil {
		t.Fatal("expected oversize source error")
	}
}

func TestValidateRunRequestNoTests(t *testing.T) {
	registry := loadRegistry(t)

	req := &RunRequest{
		Language: "py3",
		Source:   "print('hello')",
		Tests:    []TestCase{},
	}

	err := ValidateRunRequest(req, registry)

	if err == nil {
		t.Fatal("expected missing tests error")
	}
}
