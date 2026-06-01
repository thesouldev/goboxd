package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadLanguages_Valid(t *testing.T) {
	yaml := `languages:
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
  - id: cpp
    name: C++
    source_filename: solution.cpp
    artifact: solution
    build:
      cmd: /usr/bin/g++
      args: ["{{flags}}", "-o", "{{artifact}}", "{{source}}"]
      limits:
        wall_time_s: 30
        memory_kb: 1048576
        max_processes: 100
      flag_allowlist:
        - "-O0"
        - "-O1"
        - "-O2"
        - "-O3"
        - "-std=*"
    run:
      cmd: "./{{artifact}}"
      limits:
        wall_time_s: 3
        memory_kb: 524288
        max_processes: 64
`
	dir := t.TempDir()
	path := filepath.Join(dir, "languages.yaml")
	os.WriteFile(path, []byte(yaml), 0644)

	reg, err := LoadLanguages(path)
	if err != nil {
		t.Fatalf("LoadLanguages() error = %v", err)
	}

	if len(reg.Languages) != 2 {
		t.Errorf("got %d languages, want 2", len(reg.Languages))
	}

	py3 := reg.Languages["py3"]
	if py3 == nil {
		t.Fatal("py3 not found")
	}
	if py3.Name != "Python 3" {
		t.Errorf("py3.Name = %q, want %q", py3.Name, "Python 3")
	}
	if py3.Build != nil {
		t.Error("py3 should not have build step")
	}

	cpp := reg.Languages["cpp"]
	if cpp == nil {
		t.Fatal("cpp not found")
	}
	if cpp.Build == nil {
		t.Fatal("cpp should have build step")
	}
	if len(cpp.Build.FlagAllowlist) != 5 {
		t.Errorf("cpp flag_allowlist length = %d, want 5", len(cpp.Build.FlagAllowlist))
	}
}

func TestLoadLanguages_MissingID(t *testing.T) {
	yaml := `languages:
  - name: Python 3
    source_filename: solution.py
    run:
      cmd: /usr/bin/python3
      args: ["{{source}}"]
      limits:
        wall_time_s: 9
        memory_kb: 102400
        max_processes: 100
`
	dir := t.TempDir()
	path := filepath.Join(dir, "languages.yaml")
	os.WriteFile(path, []byte(yaml), 0644)

	_, err := LoadLanguages(path)
	if err == nil {
		t.Error("expected error for missing id")
	}
}

func TestLoadLanguages_DuplicateID(t *testing.T) {
	yaml := `languages:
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
  - id: py3
    name: Python 3 Duplicate
    source_filename: solution.py
    run:
      cmd: /usr/bin/python3
      args: ["{{source}}"]
      limits:
        wall_time_s: 9
        memory_kb: 102400
        max_processes: 100
`
	dir := t.TempDir()
	path := filepath.Join(dir, "languages.yaml")
	os.WriteFile(path, []byte(yaml), 0644)

	_, err := LoadLanguages(path)
	if err == nil {
		t.Error("expected error for duplicate id")
	}
}

func TestLoadLanguages_Empty(t *testing.T) {
	yaml := `languages: []`
	dir := t.TempDir()
	path := filepath.Join(dir, "languages.yaml")
	os.WriteFile(path, []byte(yaml), 0644)

	_, err := LoadLanguages(path)
	if err == nil {
		t.Error("expected error for empty languages")
	}
}

func TestLoadLanguages_InvalidLimits(t *testing.T) {
	yaml := `languages:
  - id: py3
    name: Python 3
    source_filename: solution.py
    run:
      cmd: /usr/bin/python3
      args: ["{{source}}"]
      limits:
        wall_time_s: 0
        memory_kb: 102400
        max_processes: 100
`
	dir := t.TempDir()
	path := filepath.Join(dir, "languages.yaml")
	os.WriteFile(path, []byte(yaml), 0644)

	_, err := LoadLanguages(path)
	if err == nil {
		t.Error("expected error for zero wall_time_s")
	}
}
