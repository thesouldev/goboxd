package sandbox

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	cgroupRoot   = "/sys/fs/cgroup"
	cgroupPrefix = "sandbox-"
)

type cgroup string

func (c cgroup) write(file, value string) error {
	return os.WriteFile(filepath.Join(string(c), file), []byte(value), 0o600) //nolint:gosec
}

// read returns the value of a cgroup file, or of one key in a flat-keyed file.
func (c cgroup) read(file, key string) (int64, error) {
	data, err := os.ReadFile(filepath.Join(string(c), file)) //nolint:gosec
	if err != nil {
		return 0, err
	}
	for line := range strings.Lines(string(data)) {
		fields := strings.Fields(line)
		if key == "" && len(fields) == 1 || len(fields) == 2 && fields[0] == key {
			return strconv.ParseInt(fields[len(fields)-1], 10, 64)
		}
	}
	return 0, fmt.Errorf("%s has no value for %q", file, key)
}

// delegateCgroups moves all processes of the container into a child cgroup.
// cgroup v2 only allows controller delegation from a cgroup without processes.
func delegateCgroups() error {
	root := cgroup(cgroupRoot)
	supervisor := cgroup(filepath.Join(cgroupRoot, "supervisor"))
	if err := os.Mkdir(string(supervisor), 0o750); err != nil && !errors.Is(err, os.ErrExist) {
		return fmt.Errorf("cgroup v2 must be writable: %w", err)
	}
	for range 10 {
		pids, err := os.ReadFile(filepath.Join(cgroupRoot, "cgroup.procs"))
		if err != nil {
			return err
		}
		if len(pids) == 0 {
			break
		}
		for _, pid := range strings.Fields(string(pids)) {
			if err := supervisor.write("cgroup.procs", pid); err != nil && !errors.Is(err, syscall.ESRCH) {
				return err
			}
		}
	}
	available, err := os.ReadFile(filepath.Join(cgroupRoot, "cgroup.controllers"))
	if err != nil {
		return err
	}
	for _, controller := range []string{"memory", "pids", "cpu"} {
		if !strings.Contains(string(available), controller) {
			return fmt.Errorf("cgroup controller %q is not available", controller)
		}
	}
	return root.write("cgroup.subtree_control", "+"+strings.Join(strings.Fields(string(available)), " +"))
}

func newCgroup(id string, limits Limits) (cgroup, error) {
	cg := cgroup(filepath.Join(cgroupRoot, cgroupPrefix+id))
	if err := os.Mkdir(string(cg), 0o750); err != nil {
		return "", err
	}
	settings := [][2]string{
		{"memory.max", strconv.FormatInt(limits.Memory+sandboxMemory, 10)},
		{"memory.swap.max", "0"},
		{"memory.oom.group", "1"},
		{"pids.max", strconv.Itoa(hostThreads(limits.Processes))},
		{"cpu.max", "100000 100000"},
	}
	for _, setting := range settings {
		// memory.swap.max does not exist without swap accounting.
		if err := cg.write(setting[0], setting[1]); err != nil && (setting[0] != "memory.swap.max" || !errors.Is(err, os.ErrNotExist)) {
			cg.remove()
			return "", err
		}
	}
	return cg, nil
}

func (c cgroup) kill() {
	_ = c.write("cgroup.kill", "1")
}

// remove retries because process termination after cgroup.kill is asynchronous.
func (c cgroup) remove() {
	c.kill()
	for range 400 {
		children, _ := filepath.Glob(filepath.Join(string(c), "*", "cgroup.procs"))
		for _, child := range children {
			_ = syscall.Rmdir(filepath.Dir(child))
		}
		if err := syscall.Rmdir(string(c)); err == nil || errors.Is(err, syscall.ENOENT) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}
