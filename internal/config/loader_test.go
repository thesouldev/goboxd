package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRegistryDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "languages.yaml")
	data := []byte(`languages:
  - id: py3
    name: Python 3
    source_filename: solution.py
    run:
      cmd: /usr/bin/python3
      args: ["{{source}}"]
      limits:
        wall_time_s: 9
        memory_kb: 102400
        max_processes: 100
      flag_allowlist: []
`)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	reg, err := LoadRegistry(path)
	if err != nil {
		t.Fatalf("LoadRegistry error: %v", err)
	}
	if len(reg.Languages) != 1 {
		t.Fatalf("expected 1 language, got %d", len(reg.Languages))
	}
	lang := reg.Languages[0]
	if lang.SourceFilenameStrategy != FilenameFromConfig {
		t.Fatalf("expected source strategy from_config, got %s", lang.SourceFilenameStrategy)
	}
	if lang.ArtifactFilenameStrategy != FilenameFromRequest {
		t.Fatalf("expected artifact strategy from_request, got %s", lang.ArtifactFilenameStrategy)
	}
}

func TestLoadRegistryInvalidLimits(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "languages.yaml")
	data := []byte(`languages:
  - id: bad
    name: Bad
    source_filename: bad.py
    run:
      cmd: /usr/bin/python3
      args: ["{{source}}"]
      limits:
        wall_time_s: 0
        memory_kb: 102400
        max_processes: 100
      flag_allowlist: []
`)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	if _, err := LoadRegistry(path); err == nil {
		t.Fatalf("expected error for invalid limits")
	}
}
