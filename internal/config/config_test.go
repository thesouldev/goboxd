package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/thesouldev/goboxd/internal/config"
)

func TestLoadRegistry_Valid(t *testing.T) {
	yaml := `
languages:
  - id: py3
    name: "Python 3"
    source_filename: solution.py
    run:
      cmd: /usr/bin/python3
      args: ["{{source}}"]
      limits:
        wall_time_s: 9
        memory_kb: 102400
        max_processes: 100
`
	path := writeTempYAML(t, yaml)
	reg, err := config.LoadRegistry(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(reg.Languages) != 1 {
		t.Fatalf("expected 1 language, got %d", len(reg.Languages))
	}
	lang := reg.Lookup("py3")
	if lang == nil {
		t.Fatal("expected to find py3")
	}
	if lang.Name != "Python 3" {
		t.Errorf("expected name Python 3, got %q", lang.Name)
	}
}

func TestLoadRegistry_DuplicateID(t *testing.T) {
	yaml := `
languages:
  - id: py3
    name: "Python 3"
    source_filename: solution.py
    run:
      cmd: /usr/bin/python3
      args: ["{{source}}"]
  - id: py3
    name: "Python 3 Duplicate"
    source_filename: solution.py
    run:
      cmd: /usr/bin/python3
      args: ["{{source}}"]
`
	path := writeTempYAML(t, yaml)
	_, err := config.LoadRegistry(path)
	if err == nil {
		t.Fatal("expected error for duplicate language id, got nil")
	}
}

func TestLoadRegistry_Empty(t *testing.T) {
	yaml := `languages: []`
	path := writeTempYAML(t, yaml)
	_, err := config.LoadRegistry(path)
	if err == nil {
		t.Fatal("expected error for empty language list, got nil")
	}
}

func TestLimitsMerge_TightenApplied(t *testing.T) {
	defaults := config.Limits{WallTimeS: 10, MemoryKB: 1024, MaxProcesses: 100}
	override := config.Limits{WallTimeS: 5, MemoryKB: 512, MaxProcesses: 50}
	merged := defaults.Merge(override)
	if merged.WallTimeS != 5 {
		t.Errorf("expected WallTimeS=5, got %d", merged.WallTimeS)
	}
	if merged.MemoryKB != 512 {
		t.Errorf("expected MemoryKB=512, got %d", merged.MemoryKB)
	}
	if merged.MaxProcesses != 50 {
		t.Errorf("expected MaxProcesses=50, got %d", merged.MaxProcesses)
	}
}

func TestLimitsMerge_LoosenIgnored(t *testing.T) {
	defaults := config.Limits{WallTimeS: 10, MemoryKB: 1024, MaxProcesses: 100}
	loosen := config.Limits{WallTimeS: 999, MemoryKB: 999999, MaxProcesses: 999}
	merged := defaults.Merge(loosen)
	if merged.WallTimeS != 10 {
		t.Errorf("expected WallTimeS to stay at 10, got %d", merged.WallTimeS)
	}
	if merged.MemoryKB != 1024 {
		t.Errorf("expected MemoryKB to stay at 1024, got %d", merged.MemoryKB)
	}
}

func TestServerConfig_Defaults(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port == 0 {
		t.Error("expected default port to be set")
	}
	if cfg.MaxSourceBytes == 0 {
		t.Error("expected default MaxSourceBytes to be set")
	}
	if cfg.MaxConcurrentJobs == 0 {
		t.Error("expected default MaxConcurrentJobs to be set")
	}
	if cfg.NsjailPath == "" {
		t.Error("expected default NsjailPath to be set")
	}
}

func writeTempYAML(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "languages.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp yaml: %v", err)
	}
	return path
}
