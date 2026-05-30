// Package config loads and validates server configuration from YAML and
// environment overrides.
package config

import (
	"fmt"
	"os"
	"runtime"
	"strconv"

	"gopkg.in/yaml.v3"
)

// ServerConfig holds top-level daemon configuration.
type ServerConfig struct {
	Port              int    `yaml:"port"`
	MaxSourceBytes    int64  `yaml:"max_source_bytes"`
	MaxTests          int    `yaml:"max_tests"`
	MaxConcurrentJobs int    `yaml:"max_concurrent_jobs"`
	MaxOutputBytes    int64  `yaml:"max_output_bytes"`
	NsjailPath        string `yaml:"nsjail_path"`
	JailDir           string `yaml:"jail_dir"`
	LanguagesFile     string `yaml:"languages_file"`
	LogFormat         string `yaml:"log_format"` // "json" | "text"
	OrphanMaxAgeMin   int    `yaml:"orphan_max_age_min"`
}

// defaults fills unset fields with sensible values.
func (c *ServerConfig) defaults() {
	if c.Port == 0 {
		c.Port = 8080
	}
	if c.MaxSourceBytes == 0 {
		c.MaxSourceBytes = 256 * 1024 // 256 KiB
	}
	if c.MaxTests == 0 {
		c.MaxTests = 50
	}
	if c.MaxConcurrentJobs == 0 {
		c.MaxConcurrentJobs = runtime.NumCPU()
	}
	if c.MaxOutputBytes == 0 {
		c.MaxOutputBytes = 1 * 1024 * 1024 // 1 MiB
	}
	if c.NsjailPath == "" {
		c.NsjailPath = "/usr/local/bin/nsjail"
	}
	if c.JailDir == "" {
		c.JailDir = "/tmp/goboxd-jails"
	}
	if c.LanguagesFile == "" {
		c.LanguagesFile = "/etc/goboxd/languages.yaml"
	}
	if c.LogFormat == "" {
		c.LogFormat = "json"
	}
	if c.OrphanMaxAgeMin == 0 {
		c.OrphanMaxAgeMin = 10
	}
}

// applyEnv overrides fields from environment variables.
func (c *ServerConfig) applyEnv() {
	if v := os.Getenv("GOBOXD_PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.Port = n
		}
	}
	if v := os.Getenv("GOBOXD_MAX_CONCURRENT_JOBS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.MaxConcurrentJobs = n
		}
	}
	if v := os.Getenv("GOBOXD_NSJAIL_PATH"); v != "" {
		c.NsjailPath = v
	}
	if v := os.Getenv("GOBOXD_JAIL_DIR"); v != "" {
		c.JailDir = v
	}
	if v := os.Getenv("GOBOXD_LANGUAGES_FILE"); v != "" {
		c.LanguagesFile = v
	}
	if v := os.Getenv("GOBOXD_LOG_FORMAT"); v != "" {
		c.LogFormat = v
	}
}

// Load reads a YAML config file (path may be empty for pure env config),
// applies defaults, and applies environment overrides.
func Load(path string) (*ServerConfig, error) {
	cfg := &ServerConfig{}

	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("reading config %q: %w", path, err)
		}
		if err == nil {
			if err := yaml.Unmarshal(data, cfg); err != nil {
				return nil, fmt.Errorf("parsing config %q: %w", path, err)
			}
		}
	}

	cfg.defaults()
	cfg.applyEnv()
	return cfg, nil
}
