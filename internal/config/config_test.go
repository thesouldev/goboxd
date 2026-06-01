package config

import (
  "os"
  "path/filepath"
  "testing"
)

func TestLoadConfig(t *testing.T) {
  type testCase struct {
    name        string // Description of the test
    yamlContent string // The raw YAML payload for this case
    expectError bool   // Do we ecpect LoadConfig to fail?

    // Function to perform custom assertion if the parsing suceeds
    validate func(t *testing.T, cfg *Config)
  }
  tests := []testCase{
    {
      name: "Valid Multilang Configuration",
      yamlContent: `
languages:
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
      flag_allowlist: ["-u", "-O"]

  - id: cpp
    name: C++
    source_filename: solution.cpp
    artifact: solution
    version_probe: /usr/bin/g++ --version
    build:
      cmd: /usr/bin/g++
      args: ["{{flags}}", "-o", "{{artifact}}", "{{source}}"]
      limits: { wall_time_s: 3, memory_kb: 1048576, max_processes: 100 }
      flag_allowlist: ["-O0", "-O1", "-O2", "-O3", "-Wall", "-Wextra", "-std=*"]
    run:
      cmd: ./{{artifact}}
      limits: { wall_time_s: 3, memory_kb: 524288, max_processes: 64 }
      flag_allowlist: ["--help"]
    `,
      expectError: false,
      validate: func(t *testing.T, cfg *Config) {
        if len(cfg.Languages) != 2 {
          t.Errorf("Expected 2 languages, got %d", len(cfg.Languages))
        }
        // Verify Python has no build step (pointer is nil)
        if cfg.Languages[0].Build != nil {
          t.Error("Expected Python Build pointer to be nil, but it wasn't")
        }
        // Verify C++ has an allocated build step (pointer is NOT nil)
        if cfg.Languages[1].Build == nil {
          t.Error("Expected C++ Build pointer to be populated, but it was nil")
        }
      },
    },
    {
      name: "Missing Optional Build Steps Gracefully",
      yamlContent: `
languages:
  - id: js
    name: Node.js
    source_filename: index.js
    run:
      cmd: /usr/bin/node
      limits: { wall_time_s: 5, memory_kb: 256000, max_processes: 20 }
      flag_allowlist: []
`,
      expectError: false,
      validate: func(t *testing.T, cfg *Config) {
        if cfg.Languages[0].Build != nil {
          t.Error("Expected Build step to be nil for JavaScript")
        }
      },
    },
  }

  for _, tc := range tests {
    t.Run(tc.name, func(t *testing.T) {
      // Create a distinct temporary file for each distinct test row
      tmpDir := t.TempDir()
      tmpFile := filepath.Join(tmpDir, "config.yaml")

      if err := os.WriteFile(tmpFile, []byte(tc.yamlContent), 0666); err != nil {
        t.Fatalf("Failed to setup test file: %v", err)
      }

      // Run our target function
      cfg, err := LoadConfig(tmpFile)

      // Check if the error presence matches our expectation
      if (err != nil) != tc.expectError {
        t.Fatalf("LoadConfig() error = %v, expected error = %v", err, tc.expectError)
      }

      if !tc.expectError && tc.validate != nil {
        tc.validate(t, cfg)
      }
    })
  }
}

func TestLoadConfig_MissingFile(t *testing.T) {
  // A quick seperate edge case for an completely missing file path
  _, err := LoadConfig("2c6d93a8-5a6e-4522-b50c-4b1ee4a8ccc2.yaml")
  if err == nil {
    t.Error("Expected an error for a missing file, got nil")
  }
}
