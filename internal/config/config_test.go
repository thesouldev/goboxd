package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad_ValidConfig(t *testing.T) {
	yaml := `
server:
  port: 9090
  max_request_body_bytes: 1048576
defaults:
  limits:
    wall_time_s: 15
    memory_kb: 131072
    max_processes: 32
languages:
  - id: python
    name: Python 3
    type: interpreted
    source_ext: .py
    default_source_filename: solution.py
    run_cmd: ["python3", "{source}"]
    default_limits:
      wall_time_s: 5
      memory_kb: 262144
      max_processes: 64
`
	path := writeTempFile(t, yaml)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Server.Port != 9090 {
		t.Errorf("expected port 9090, got %d", cfg.Server.Port)
	}
	if cfg.Server.MaxRequestBody != 1048576 {
		t.Errorf("expected max body 1048576, got %d", cfg.Server.MaxRequestBody)
	}
	if len(cfg.Languages) != 1 {
		t.Fatalf("expected 1 language, got %d", len(cfg.Languages))
	}
	if cfg.Languages[0].ID != "python" {
		t.Errorf("expected language id 'python', got %q", cfg.Languages[0].ID)
	}
}

func TestLoad_DefaultValues(t *testing.T) {
	yaml := `
languages:
  - id: python
    name: Python 3
    type: interpreted
    source_ext: .py
    default_source_filename: solution.py
    run_cmd: ["python3", "{source}"]
`
	path := writeTempFile(t, yaml)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Server.Port != 8080 {
		t.Errorf("expected default port 8080, got %d", cfg.Server.Port)
	}
	if cfg.Server.MaxRequestBody != 512*1024 {
		t.Errorf("expected default max body %d, got %d", 512*1024, cfg.Server.MaxRequestBody)
	}
	// Language should inherit default limits
	if cfg.Languages[0].DefaultLimits.WallTimeS != 10 {
		t.Errorf("expected default wall_time_s 10, got %d", cfg.Languages[0].DefaultLimits.WallTimeS)
	}
}

func TestLoad_MissingFile(t *testing.T) {
	_, err := Load("/nonexistent/config.yaml")
	if err == nil {
		t.Error("expected error for missing file")
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	path := writeTempFile(t, "{{invalid yaml")

	_, err := Load(path)
	if err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestLoad_NoLanguages(t *testing.T) {
	yaml := `
server:
  port: 8080
languages: []
`
	path := writeTempFile(t, yaml)

	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "at least one language") {
		t.Errorf("expected 'at least one language' error, got: %v", err)
	}
}

func TestLoad_DuplicateLanguageID(t *testing.T) {
	yaml := `
languages:
  - id: python
    name: Python 3
    type: interpreted
    source_ext: .py
    default_source_filename: solution.py
    run_cmd: ["python3", "{source}"]
  - id: python
    name: Python 3 Again
    type: interpreted
    source_ext: .py
    default_source_filename: solution.py
    run_cmd: ["python3", "{source}"]
`
	path := writeTempFile(t, yaml)

	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "duplicate language id") {
		t.Errorf("expected 'duplicate language id' error, got: %v", err)
	}
}

func TestLoad_MissingRunCmd(t *testing.T) {
	yaml := `
languages:
  - id: broken
    name: Broken
    type: interpreted
    source_ext: .py
    default_source_filename: solution.py
    run_cmd: []
`
	path := writeTempFile(t, yaml)

	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "missing run_cmd") {
		t.Errorf("expected 'missing run_cmd' error, got: %v", err)
	}
}

func TestLoad_CompiledWithoutCompileCmd(t *testing.T) {
	yaml := `
languages:
  - id: cpp
    name: C++
    type: compiled
    source_ext: .cpp
    default_source_filename: solution.cpp
    run_cmd: ["./solution"]
    compile_cmd: []
`
	path := writeTempFile(t, yaml)

	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "compile_cmd") {
		t.Errorf("expected 'compile_cmd' error, got: %v", err)
	}
}

func TestLanguageEntry_IsCompiled(t *testing.T) {
	compiled := LanguageEntry{Type: "compiled"}
	if !compiled.IsCompiled() {
		t.Error("expected IsCompiled() to be true for 'compiled' type")
	}

	interpreted := LanguageEntry{Type: "interpreted"}
	if interpreted.IsCompiled() {
		t.Error("expected IsCompiled() to be false for 'interpreted' type")
	}
}

func writeTempFile(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	return path
}
