package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Limits defines resource limits for a build or run step.
type Limits struct {
	WallTimeS    int `yaml:"wall_time_s" json:"wall_time_s"`
	MemoryKB     int `yaml:"memory_kb" json:"memory_kb"`
	MaxProcesses int `yaml:"max_processes" json:"max_processes"`
}

// Step defines a build or run step configuration.
type Step struct {
	Cmd           string   `yaml:"cmd" json:"cmd"`
	Args          []string `yaml:"args" json:"args"`
	Limits        Limits   `yaml:"limits" json:"limits"`
	FlagAllowlist []string `yaml:"flag_allowlist,omitempty" json:"flag_allowlist,omitempty"`
}

// Language defines a language configuration.
type Language struct {
	ID                       string `yaml:"id" json:"id"`
	Name                     string `yaml:"name" json:"name"`
	SourceFilename           string `yaml:"source_filename,omitempty" json:"source_filename,omitempty"`
	SourceFilenameStrategy   string `yaml:"source_filename_strategy,omitempty" json:"source_filename_strategy,omitempty"`
	Artifact                 string `yaml:"artifact,omitempty" json:"artifact,omitempty"`
	ArtifactFilenameStrategy string `yaml:"artifact_filename_strategy,omitempty" json:"artifact_filename_strategy,omitempty"`
	Build                    *Step  `yaml:"build,omitempty" json:"build,omitempty"`
	Run                      Step   `yaml:"run" json:"run"`
}

// LanguagesConfig is the top-level YAML structure.
type LanguagesConfig struct {
	Languages []Language `yaml:"languages"`
}

// Registry holds all loaded languages indexed by ID.
type Registry struct {
	Languages map[string]*Language
	Order     []string
}

// LoadLanguages reads and validates the languages YAML file.
func LoadLanguages(path string) (*Registry, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve path: %w", err)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("read languages config: %w", err)
	}

	var cfg LanguagesConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse languages config: %w", err)
	}

	reg := &Registry{
		Languages: make(map[string]*Language, len(cfg.Languages)),
	}

	for i := range cfg.Languages {
		lang := &cfg.Languages[i]
		if err := validateLanguage(lang); err != nil {
			return nil, fmt.Errorf("language %q: %w", lang.ID, err)
		}
		if _, exists := reg.Languages[lang.ID]; exists {
			return nil, fmt.Errorf("duplicate language id: %s", lang.ID)
		}
		reg.Languages[lang.ID] = lang
		reg.Order = append(reg.Order, lang.ID)
	}

	if len(reg.Languages) == 0 {
		return nil, fmt.Errorf("no languages configured")
	}

	return reg, nil
}

func validateLanguage(lang *Language) error {
	if lang.ID == "" {
		return fmt.Errorf("id is required")
	}
	if lang.Name == "" {
		return fmt.Errorf("name is required")
	}
	if lang.SourceFilename == "" && lang.SourceFilenameStrategy == "" {
		return fmt.Errorf("source_filename or source_filename_strategy is required")
	}
	if lang.Run.Cmd == "" {
		return fmt.Errorf("run.cmd is required")
	}
	if lang.Run.Limits.WallTimeS <= 0 {
		return fmt.Errorf("run.limits.wall_time_s must be positive")
	}
	if lang.Run.Limits.MemoryKB <= 0 {
		return fmt.Errorf("run.limits.memory_kb must be positive")
	}
	if lang.Build != nil {
		if lang.Build.Cmd == "" {
			return fmt.Errorf("build.cmd is required when build is specified")
		}
		if lang.Build.Limits.WallTimeS <= 0 {
			return fmt.Errorf("build.limits.wall_time_s must be positive")
		}
		if lang.Build.Limits.MemoryKB <= 0 {
			return fmt.Errorf("build.limits.memory_kb must be positive")
		}
	}
	return nil
}
