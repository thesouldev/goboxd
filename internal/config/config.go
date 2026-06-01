// Package config loads and parses the global language registry
package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Languages []Language `yaml:"languages"`
}

type Language struct {
	ID             string      `yaml:"id"`
	Name           string      `yaml:"name"`
	SourceFilename string      `yaml:"source_filename"`
	Artifact       string      `yaml:"artifact,omitempty"`
	VersionProbe   string      `yaml:"version_probe,omitempty"`
	Build          *StepConfig `yaml:"build,omitempty"` // Pointer used so it can be nil if absent
	Run            StepConfig  `yaml:"run"`
}

type StepConfig struct {
	Cmd           string   `yaml:"cmd"`
	Args          []string `yaml:"args,omitempty"`
	Limits        Limits   `yaml:"limits"`
	FlagAllowlist []string `yaml:"flag_allowlist"`
}

type Limits struct {
	WallTimeS    int `yaml:"wall_time_s"`
	MemoryKb     int `yaml:"memory_kb"`
	MaxProcesses int `yaml:"max_processes"`
}

func LoadConfig(path string) (*Config, error) {
	// Load the registry file
	yamlfile, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config

	// Unmarshal the YAML data into struct
	if err := yaml.Unmarshal(yamlfile, &config); err != nil {
		return nil, err
	}

	return &config, nil
}
