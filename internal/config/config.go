package config

import (
	"os"

	"github.com/aditya-191005/goboxd/internal/models"
	"gopkg.in/yaml.v3"
)

type Language struct {
	Name     string `yaml:"name"`
	Image    string `yaml:"image"`
	Filename string `yaml:"filename"`

	Compile []string `yaml:"compile"`
	Run     []string `yaml:"run"`

	// Dynamically assigned during queue worker job processing
	Limits *models.Limits
}

type Config struct {
	Languages map[string]Language `yaml:"languages"`
}

type LanguageRegistry map[string]Language

func LoadConfig(path string) (*Config, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config

	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}

func BuildRegistry(cfg *Config) LanguageRegistry {
	return cfg.Languages
}
