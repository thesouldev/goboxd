package config

import (
	"os"
	"testing"
)

func TestDefaultReturnsCorrectDefaults(t *testing.T) {
	// Clear any existing environment variables
	os.Unsetenv("GOBOXD_PORT")
	os.Unsetenv("GOBOXD_JAIL_ROOT")

	cfg := Default()

	if cfg.Port != "8080" {
		t.Errorf("Port: got %q, want %q", cfg.Port, "8080")
	}

	if cfg.JailRoot != "/tmp/goboxd" {
		t.Errorf("JailRoot: got %q, want %q", cfg.JailRoot, "/tmp/goboxd")
	}

	if cfg.MaxSourceBytes != 256*1024 {
		t.Errorf("MaxSourceBytes: got %d, want %d", cfg.MaxSourceBytes, 256*1024)
	}

	if cfg.MaxTests != 50 {
		t.Errorf("MaxTests: got %d, want %d", cfg.MaxTests, 50)
	}

	if cfg.MaxStdinBytes != 64*1024 {
		t.Errorf("MaxStdinBytes: got %d, want %d", cfg.MaxStdinBytes, 64*1024)
	}

	if cfg.MaxExpectedStdoutBytes != 64*1024 {
		t.Errorf("MaxExpectedStdoutBytes: got %d, want %d", cfg.MaxExpectedStdoutBytes, 64*1024)
	}

	if cfg.MaxCapturedStdoutBytes != 64*1024 {
		t.Errorf("MaxCapturedStdoutBytes: got %d, want %d", cfg.MaxCapturedStdoutBytes, 64*1024)
	}

	if cfg.MaxCapturedStderrBytes != 64*1024 {
		t.Errorf("MaxCapturedStderrBytes: got %d, want %d", cfg.MaxCapturedStderrBytes, 64*1024)
	}
}

func TestDefaultReadsPortFromEnvironment(t *testing.T) {
	// Save original values
	originalPort := os.Getenv("GOBOXD_PORT")
	defer func() {
		if originalPort != "" {
			os.Setenv("GOBOXD_PORT", originalPort)
		} else {
			os.Unsetenv("GOBOXD_PORT")
		}
	}()

	os.Setenv("GOBOXD_PORT", "9090")
	cfg := Default()

	if cfg.Port != "9090" {
		t.Errorf("Port: got %q, want %q", cfg.Port, "9090")
	}
}

func TestDefaultReadsJailRootFromEnvironment(t *testing.T) {
	// Save original values
	originalJailRoot := os.Getenv("GOBOXD_JAIL_ROOT")
	defer func() {
		if originalJailRoot != "" {
			os.Setenv("GOBOXD_JAIL_ROOT", originalJailRoot)
		} else {
			os.Unsetenv("GOBOXD_JAIL_ROOT")
		}
	}()

	os.Setenv("GOBOXD_JAIL_ROOT", "/custom/jail")
	cfg := Default()

	if cfg.JailRoot != "/custom/jail" {
		t.Errorf("JailRoot: got %q, want %q", cfg.JailRoot, "/custom/jail")
	}
}

func TestDefaultReadsBothEnvironmentVariables(t *testing.T) {
	// Save original values
	originalPort := os.Getenv("GOBOXD_PORT")
	originalJailRoot := os.Getenv("GOBOXD_JAIL_ROOT")
	defer func() {
		if originalPort != "" {
			os.Setenv("GOBOXD_PORT", originalPort)
		} else {
			os.Unsetenv("GOBOXD_PORT")
		}
		if originalJailRoot != "" {
			os.Setenv("GOBOXD_JAIL_ROOT", originalJailRoot)
		} else {
			os.Unsetenv("GOBOXD_JAIL_ROOT")
		}
	}()

	os.Setenv("GOBOXD_PORT", "3000")
	os.Setenv("GOBOXD_JAIL_ROOT", "/var/jail")
	cfg := Default()

	if cfg.Port != "3000" {
		t.Errorf("Port: got %q, want %q", cfg.Port, "3000")
	}

	if cfg.JailRoot != "/var/jail" {
		t.Errorf("JailRoot: got %q, want %q", cfg.JailRoot, "/var/jail")
	}
}
