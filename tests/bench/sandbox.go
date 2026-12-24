//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	cgroupRoot = "/sys/fs/cgroup"
	rootfs     = "/rootfs"
	stateDir   = "/run/runsc"
	boxDir     = "/run/boxes"

	// Sandbox users are mapped to this host range, so they are never host root.
	hostIDBase = 100000
	guestID    = 65534

	guestProcesses = 64
)

type job struct {
	args     []string
	workDir  string
	memoryMB int64
	pids     int
	timeout  time.Duration
}

type result struct {
	exitCode   int
	wall       time.Duration
	cpu        time.Duration
	peakMemory int64
	oomKilled  bool
	timedOut   bool
	stdout     string
	stderr     string
}

type runner func(ctx context.Context, j job) (result, error)

var runners = map[string]runner{
	"native": runNative,
	"gvisor": runGVisor,
}

// Reading one image file is faster for gVisor than a folder of many files.
var imageAnnotations = object{
	"dev.gvisor.spec.rootfs.type":   "erofs",
	"dev.gvisor.spec.rootfs.source": "/rootfs.erofs",
}

var nextID atomic.Int64

func write(path, value string) error {
	return os.WriteFile(path, []byte(value), 0o600)
}

// delegateCgroup moves this process into a child cgroup, because cgroup v2
// only lets a group pass on its controllers when it holds no processes.
func delegateCgroup() error {
	supervisor := filepath.Join(cgroupRoot, "supervisor")
	if err := os.MkdirAll(supervisor, 0o755); err != nil {
		return err
	}
	if err := write(filepath.Join(supervisor, "cgroup.procs"), "0"); err != nil {
		return err
	}
	return write(filepath.Join(cgroupRoot, "cgroup.subtree_control"), "+memory +pids +cpu")
}

// inBox runs fn with a fresh limited cgroup and reads the usage afterwards.
func inBox(j job, fn func(id, cgroup string) (result, error)) (result, error) {
	id := fmt.Sprintf("box-%d", nextID.Add(1))
	cgroup := filepath.Join(cgroupRoot, id)
	if err := os.Mkdir(cgroup, 0o755); err != nil {
		return result{}, err
	}
	defer removeCgroup(cgroup)

	limits := map[string]string{
		"memory.max":       strconv.FormatInt(j.memoryMB<<20, 10),
		"memory.swap.max":  "0",
		"memory.oom.group": "1",
		"pids.max":         strconv.Itoa(j.pids),
		"cpu.max":          "100000 100000",
	}
	for name, value := range limits {
		if err := write(filepath.Join(cgroup, name), value); err != nil {
			return result{}, err
		}
	}

	res, err := fn(id, cgroup)
	if err != nil {
		return result{}, err
	}
	res.peakMemory = readStat(filepath.Join(cgroup, "memory.peak"), "")
	res.oomKilled = readStat(filepath.Join(cgroup, "memory.events"), "oom_kill") > 0
	res.cpu = time.Duration(readStat(filepath.Join(cgroup, "cpu.stat"), "usage_usec")) * time.Microsecond
	return res, nil
}

// removeCgroup retries because the kernel empties a killed group asynchronously.
func removeCgroup(path string) {
	_ = write(filepath.Join(path, "cgroup.kill"), "1")
	for range 200 {
		children, _ := filepath.Glob(filepath.Join(path, "*", "cgroup.procs"))
		for _, child := range children {
			_ = syscall.Rmdir(filepath.Dir(child))
		}
		if err := syscall.Rmdir(path); err == nil || errors.Is(err, syscall.ENOENT) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// readStat reads one number from a cgroup file, by key when the file has keys.
func readStat(path, key string) int64 {
	data, err := os.ReadFile(path)
	if err != nil {
		return -1
	}
	for line := range strings.Lines(string(data)) {
		fields := strings.Fields(line)
		if len(fields) == 1 && key == "" || len(fields) == 2 && fields[0] == key {
			n, err := strconv.ParseInt(fields[len(fields)-1], 10, 64)
			if err != nil {
				return -1
			}
			return n
		}
	}
	return -1
}

// execute runs cmd and kills everything in cgroup when the time is up.
func execute(ctx context.Context, cmd *exec.Cmd, cgroup string, timeout time.Duration) (result, error) {
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	if err := cmd.Start(); err != nil {
		return result{}, err
	}
	stop := context.AfterFunc(ctx, func() {
		_ = write(filepath.Join(cgroup, "cgroup.kill"), "1")
	})
	err := cmd.Wait()
	wall := time.Since(start)
	stopped := !stop()

	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		return result{}, err
	}
	return result{
		exitCode: cmd.ProcessState.ExitCode(),
		wall:     wall,
		timedOut: stopped,
		stdout:   stdout.String(),
		stderr:   stderr.String(),
	}, nil
}

func environment() []string {
	return []string{"PATH=/usr/local/bin:/usr/bin:/bin", "HOME=/work", "LANG=C.UTF-8"}
}

func runNative(ctx context.Context, j job) (result, error) {
	return inBox(j, func(_, cgroup string) (result, error) {
		dir, err := os.Open(cgroup)
		if err != nil {
			return result{}, err
		}
		defer func() { _ = dir.Close() }()
		cmd := exec.Command("/usr/sbin/chroot", append([]string{"--userspec=65534:65534", rootfs, "/usr/bin/env", "-C", "/" + filepath.Base(j.workDir)}, j.args...)...)
		cmd.Env = environment()
		cmd.SysProcAttr = &syscall.SysProcAttr{UseCgroupFD: true, CgroupFD: int(dir.Fd())}
		return execute(ctx, cmd, cgroup, j.timeout)
	})
}

type object = map[string]any

func ociSpec(id string, j job) object {
	mapping := []object{{"containerID": 0, "hostID": hostIDBase, "size": 65536}}
	return object{
		"ociVersion":  "1.0.2",
		"hostname":    "box",
		"annotations": imageAnnotations,
		"root":        object{"path": rootfs, "readonly": true},
		"process": object{
			"user":            object{"uid": guestID, "gid": guestID},
			"args":            j.args,
			"cwd":             "/work",
			"env":             environment(),
			"noNewPrivileges": true,
			"rlimits":         []object{{"type": "RLIMIT_NPROC", "soft": guestProcesses, "hard": guestProcesses}},
		},
		"mounts": []object{
			{"destination": "/proc", "type": "proc", "source": "proc"},
			{"destination": "/dev", "type": "tmpfs", "source": "tmpfs"},
			{"destination": "/tmp", "type": "tmpfs", "source": "tmpfs", "options": []string{"size=64m"}},
			{"destination": "/run/postgresql", "type": "tmpfs", "source": "tmpfs", "options": []string{"mode=1777", "size=1m"}},
			{"destination": "/work", "type": "bind", "source": j.workDir, "options": []string{"rw"}},
		},
		"linux": object{
			"cgroupsPath": "/" + id + "/sandbox",
			"uidMappings": mapping,
			"gidMappings": mapping,
			"namespaces": []object{
				{"type": "pid"}, {"type": "ipc"}, {"type": "uts"}, {"type": "mount"}, {"type": "network"}, {"type": "user"},
			},
		},
	}
}

func runGVisor(ctx context.Context, j job) (result, error) {
	return inBox(j, func(id, cgroup string) (result, error) {
		bundle := filepath.Join(boxDir, id)
		if err := os.MkdirAll(bundle, 0o750); err != nil {
			return result{}, err
		}
		defer func() { _ = os.RemoveAll(bundle) }()
		spec, err := json.Marshal(ociSpec(id, j))
		if err != nil {
			return result{}, err
		}
		if err := os.WriteFile(filepath.Join(bundle, "config.json"), spec, 0o600); err != nil {
			return result{}, err
		}

		flags := []string{"--root=" + stateDir, "--platform=systrap", "--network=none", "--overlay2=none", "--directfs=false"}
		cmd := exec.Command("runsc", append(flags, "run", "--bundle="+bundle, id)...)
		res, err := execute(ctx, cmd, cgroup, j.timeout)
		if err != nil || res.exitCode != 0 {
			// A killed sandbox leaves its state behind.
			_ = exec.Command("runsc", append(flags, "delete", "--force", id)...).Run()
		}
		return res, err
	})
}
