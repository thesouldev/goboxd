package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type BuildConfig struct {
	Cmd  string   `yaml:"cmd"`
	Args []string `yaml:"args"`
}

type RunConfig struct {
	Cmd  string   `yaml:"cmd"`
	Args []string `yaml:"args"`
}

type Language struct {
	ID             string       `yaml:"id"`
	Name           string       `yaml:"name"`
	SourceFilename string       `yaml:"source_filename"`
	Artifact       string       `yaml:"artifact,omitempty"`
	Build          *BuildConfig `yaml:"build,omitempty"`
	Run            RunConfig    `yaml:"run"`
}

type Registry struct {
	Languages []Language `yaml:"languages"`
}

func LoadRegistry(path string) (*Registry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read yaml file: %w", err)
	}

	var registry Registry

	err = yaml.Unmarshal(data, &registry)
	if err != nil {
		return nil, fmt.Errorf("failed to parse yaml: %w", err)
	}

	return &registry, nil
}

func (r *Registry) Get(id string) (*Language, error) {
	for _, lang := range r.Languages {
		if lang.ID == id {
			return &lang, nil
		}
	}

	return nil, fmt.Errorf("language not supported: %s", id)
}
