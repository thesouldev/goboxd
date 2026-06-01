// Package config handles loading and validating the application configuration
// from a YAML file. It defines the server settings, default resource limits,
// and language definitions that drive the language registry.
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config is the top-level application configuration.
type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Defaults  DefaultsConfig  `yaml:"defaults"`
	Languages []LanguageEntry `yaml:"languages"`
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Port           int `yaml:"port"`
	MaxRequestBody int `yaml:"max_request_body_bytes"`
}

// DefaultsConfig holds default resource limits applied when per-request
// limits are not specified.
type DefaultsConfig struct {
	Limits LimitsConfig `yaml:"limits"`
}

// LimitsConfig defines resource limits for sandbox execution.
type LimitsConfig struct {
	WallTimeS    int `yaml:"wall_time_s"`
	MemoryKB     int `yaml:"memory_kb"`
	MaxProcesses int `yaml:"max_processes"`
}

// LanguageEntry defines a single language in the configuration.
type LanguageEntry struct {
	ID                      string       `yaml:"id"`
	Name                    string       `yaml:"name"`
	Type                    string       `yaml:"type"` // "interpreted" or "compiled"
	SourceExt               string       `yaml:"source_ext"`
	DefaultSourceFilename   string       `yaml:"default_source_filename"`
	DefaultArtifactFilename string       `yaml:"default_artifact_filename,omitempty"`
	CompileCmd              []string     `yaml:"compile_cmd"`
	RunCmd                  []string     `yaml:"run_cmd"`
	AllowedBuildFlags       []string     `yaml:"allowed_build_flags,omitempty"`
	AllowedRunFlags         []string     `yaml:"allowed_run_flags,omitempty"`
	DefaultLimits           LimitsConfig `yaml:"default_limits"`
}

// IsCompiled returns true if the language requires a compilation step.
func (l *LanguageEntry) IsCompiled() bool {
	return l.Type == "compiled"
}

// Load reads and parses a YAML configuration file from the given path.
// It applies default values for any unset fields and validates the result.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	applyDefaults(cfg)

	if err := validate(cfg); err != nil {
		return nil, fmt.Errorf("validating config: %w", err)
	}

	return cfg, nil
}

// applyDefaults fills in zero-value fields with sensible defaults.
func applyDefaults(cfg *Config) {
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}
	if cfg.Server.MaxRequestBody == 0 {
		cfg.Server.MaxRequestBody = 512 * 1024 // 512 KiB
	}
	if cfg.Defaults.Limits.WallTimeS == 0 {
		cfg.Defaults.Limits.WallTimeS = 10
	}
	if cfg.Defaults.Limits.MemoryKB == 0 {
		cfg.Defaults.Limits.MemoryKB = 262144 // 256 MiB
	}
	if cfg.Defaults.Limits.MaxProcesses == 0 {
		cfg.Defaults.Limits.MaxProcesses = 64
	}

	for i := range cfg.Languages {
		lang := &cfg.Languages[i]
		if lang.DefaultLimits.WallTimeS == 0 {
			lang.DefaultLimits.WallTimeS = cfg.Defaults.Limits.WallTimeS
		}
		if lang.DefaultLimits.MemoryKB == 0 {
			lang.DefaultLimits.MemoryKB = cfg.Defaults.Limits.MemoryKB
		}
		if lang.DefaultLimits.MaxProcesses == 0 {
			lang.DefaultLimits.MaxProcesses = cfg.Defaults.Limits.MaxProcesses
		}
	}
}

// validate checks that the configuration is internally consistent.
func validate(cfg *Config) error {
	if len(cfg.Languages) == 0 {
		return fmt.Errorf("at least one language must be configured")
	}

	seen := make(map[string]bool)
	for _, lang := range cfg.Languages {
		if lang.ID == "" {
			return fmt.Errorf("language entry missing id")
		}
		if seen[lang.ID] {
			return fmt.Errorf("duplicate language id: %s", lang.ID)
		}
		seen[lang.ID] = true

		if lang.Name == "" {
			return fmt.Errorf("language %s: missing name", lang.ID)
		}
		if len(lang.RunCmd) == 0 {
			return fmt.Errorf("language %s: missing run_cmd", lang.ID)
		}
		if lang.IsCompiled() && len(lang.CompileCmd) == 0 {
			return fmt.Errorf("language %s: compiled language must have compile_cmd", lang.ID)
		}
		if lang.SourceExt == "" {
			return fmt.Errorf("language %s: missing source_ext", lang.ID)
		}
		if lang.DefaultSourceFilename == "" {
			return fmt.Errorf("language %s: missing default_source_filename", lang.ID)
		}
	}

	return nil
}
