// Package sandbox contains nsjail command construction.
package sandbox

import (
	"fmt"
	"strconv"
)

const (
	// DefaultBinary is the executable name used when no explicit nsjail path is configured.
	DefaultBinary = "nsjail"
	defaultChroot = "/"
)

// Command is an executable plus arguments.
type Command struct {
	Program string
	Args    []string
}

// NSJailConfig contains the settings needed to wrap one command in nsjail.
type NSJailConfig struct {
	Binary  string
	Chroot  string
	WorkDir string
	Limits  Limits
	Command Command
}

// BuildNSJailCommand returns the host command used to execute a child command inside nsjail.
func BuildNSJailCommand(cfg NSJailConfig) (Command, error) {
	if cfg.WorkDir == "" {
		return Command{}, fmt.Errorf("nsjail work directory is required")
	}
	if cfg.Command.Program == "" {
		return Command{}, fmt.Errorf("nsjail child command program is required")
	}

	binary := cfg.Binary
	if binary == "" {
		binary = DefaultBinary
	}

	chroot := cfg.Chroot
	if chroot == "" {
		chroot = defaultChroot
	}

	args := []string{
		"--mode", "o",
		"--really_quiet",
		"--chroot", chroot,
		"--cwd", cfg.WorkDir,
		"--disable_proc",
		"--keep_env",
		"--env", "TMPDIR=" + cfg.WorkDir,
		"--bindmount", cfg.WorkDir + ":" + cfg.WorkDir,
	}

	if seconds := cfg.Limits.WallTimeSeconds(); seconds > 0 {
		args = append(args, "--time_limit", strconv.Itoa(seconds))
	}
	if memoryMiB := cfg.Limits.MemoryMiB(); memoryMiB > 0 {
		args = append(args, "--rlimit_as", strconv.Itoa(memoryMiB))
	}
	if cfg.Limits.MaxProcesses > 0 {
		args = append(args, "--rlimit_nproc", strconv.Itoa(cfg.Limits.MaxProcesses))
	}

	args = append(args, "--", cfg.Command.Program)
	args = append(args, cfg.Command.Args...)

	return Command{
		Program: binary,
		Args:    args,
	}, nil
}
