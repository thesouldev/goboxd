// Package config contains runtime settings for goboxd.
package config

import "os"

const (
	defaultPort                   = "8080"
	defaultJailRoot               = "/tmp/goboxd"
	defaultMaxSourceBytes         = 256 * 1024
	defaultMaxTests               = 50
	defaultMaxStdinBytes          = 64 * 1024
	defaultMaxExpectedStdoutBytes = 64 * 1024
	defaultMaxCapturedStdoutBytes = 64 * 1024
	defaultMaxCapturedStderrBytes = 64 * 1024
)

// Config stores the server-level defaults used by goboxd.
type Config struct {
	Port                   string
	JailRoot               string
	MaxSourceBytes         int64
	MaxTests               int
	MaxStdinBytes          int64
	MaxExpectedStdoutBytes int64
	MaxCapturedStdoutBytes int64
	MaxCapturedStderrBytes int64
}

// Default returns the Stage 1 default settings with environment variable overrides.
func Default() Config {
	port := os.Getenv("GOBOXD_PORT")
	if port == "" {
		port = defaultPort
	}

	jailRoot := os.Getenv("GOBOXD_JAIL_ROOT")
	if jailRoot == "" {
		jailRoot = defaultJailRoot
	}

	return Config{
		Port:                   port,
		JailRoot:               jailRoot,
		MaxSourceBytes:         defaultMaxSourceBytes,
		MaxTests:               defaultMaxTests,
		MaxStdinBytes:          defaultMaxStdinBytes,
		MaxExpectedStdoutBytes: defaultMaxExpectedStdoutBytes,
		MaxCapturedStdoutBytes: defaultMaxCapturedStdoutBytes,
		MaxCapturedStderrBytes: defaultMaxCapturedStderrBytes,
	}
}
