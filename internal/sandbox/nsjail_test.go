package sandbox

import (
	"reflect"
	"testing"
)

func TestBuildNSJailCommand(t *testing.T) {
	command, err := BuildNSJailCommand(NSJailConfig{
		WorkDir: "/tmp/goboxd/run-123",
		Limits: Limits{
			WallTimeMS:   1500,
			MemoryKB:     128 * 1024,
			MaxProcesses: 64,
		},
		Command: Command{
			Program: "python3",
			Args:    []string{"main.py"},
		},
	})
	if err != nil {
		t.Fatalf("BuildNSJailCommand returned error: %v", err)
	}

	if command.Program != DefaultBinary {
		t.Fatalf("program = %q, want %q", command.Program, DefaultBinary)
	}

	wantArgs := []string{
		"--mode", "o",
		"--really_quiet",
		"--chroot", "/",
		"--cwd", "/tmp/goboxd/run-123",
		"--disable_proc",
		"--keep_env",
		"--env", "TMPDIR=/tmp/goboxd/run-123",
		"--bindmount", "/tmp/goboxd/run-123:/tmp/goboxd/run-123",
		"--time_limit", "2",
		"--rlimit_as", "128",
		"--rlimit_nproc", "64",
		"--", "python3", "main.py",
	}
	if !reflect.DeepEqual(command.Args, wantArgs) {
		t.Fatalf("args = %#v, want %#v", command.Args, wantArgs)
	}
}

func TestBuildNSJailCommandAllowsCustomBinaryAndChroot(t *testing.T) {
	command, err := BuildNSJailCommand(NSJailConfig{
		Binary:  "/usr/local/bin/nsjail",
		Chroot:  "/sandbox-root",
		WorkDir: "/work",
		Command: Command{Program: "sh"},
	})
	if err != nil {
		t.Fatalf("BuildNSJailCommand returned error: %v", err)
	}

	if command.Program != "/usr/local/bin/nsjail" {
		t.Fatalf("program = %q, want custom binary", command.Program)
	}
	if command.Args[4] != "/sandbox-root" {
		t.Fatalf("chroot arg = %q, want /sandbox-root", command.Args[4])
	}
}

func TestBuildNSJailCommandRejectsMissingRequiredFields(t *testing.T) {
	tests := []struct {
		name string
		cfg  NSJailConfig
	}{
		{
			name: "missing workdir",
			cfg:  NSJailConfig{Command: Command{Program: "python3"}},
		},
		{
			name: "missing child program",
			cfg:  NSJailConfig{WorkDir: "/work"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := BuildNSJailCommand(tt.cfg); err == nil {
				t.Fatal("BuildNSJailCommand returned nil error")
			}
		})
	}
}

func TestLimitsConvertToNSJailUnits(t *testing.T) {
	limits := Limits{
		WallTimeMS: 1001,
		MemoryKB:   1025,
	}

	if limits.WallTimeSeconds() != 2 {
		t.Fatalf("WallTimeSeconds = %d, want 2", limits.WallTimeSeconds())
	}
	if limits.MemoryMiB() != 2 {
		t.Fatalf("MemoryMiB = %d, want 2", limits.MemoryMiB())
	}
}
