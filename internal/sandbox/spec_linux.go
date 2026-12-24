package sandbox

import (
	"fmt"
	"strconv"
)

type object = map[string]any

const (
	guestRoot = 0
	guestUser = 65534
)

// environment returns the complete environment of a sandboxed command.
func environment(home string) []string {
	return []string{
		"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
		"HOME=" + home,
		"LANG=C.UTF-8",
	}
}

// hostThreads returns the pids.max value, including gVisor's own threads.
// RLIMIT_NPROC limits untrusted code, because reaching pids.max crashes gVisor.
func hostThreads(processes int) int {
	return 128 + 4*processes
}

func ociSpec(id, image string, command Command, w *workspace) object {
	user, home, cwd := guestUser, "/tmp", WorkDir
	capabilities := []string{}
	annotations := object{
		"dev.gvisor.spec.rootfs.type":   "erofs",
		"dev.gvisor.spec.rootfs.source": image,
	}
	mounts := []object{
		{"destination": "/proc", "type": "proc", "source": "proc"},
		{"destination": "/dev", "type": "tmpfs", "source": "tmpfs"},
		{"destination": "/dev/shm", "type": "tmpfs", "source": "tmpfs", "options": []string{"mode=1777"}},
		{"destination": "/tmp", "type": "tmpfs", "source": "tmpfs", "options": []string{"mode=1777"}},
		{"destination": WorkDir, "type": "bind", "source": w.workDir(), "options": []string{"rw"}},
	}
	if command.Mode != ModeRun {
		annotations["dev.gvisor.spec.rootfs.overlay"] = "memory"
	}
	if command.Mode == ModeEvaluate {
		// Interpreters load code from the home and working directories, so
		// neither can be writable by the submission.
		user, home, cwd = guestRoot, "/root", PrivateDir
		capabilities = []string{"CAP_CHOWN", "CAP_DAC_OVERRIDE", "CAP_FOWNER", "CAP_KILL", "CAP_SETGID", "CAP_SETUID"}
		mounts = append(mounts, object{"destination": PrivateDir, "type": "bind", "source": w.privateDir(), "options": []string{"rw"}})
	}
	mapping := []object{
		{"containerID": guestRoot, "hostID": w.hostID, "size": 1},
		{"containerID": guestUser, "hostID": w.hostID + 1, "size": 1},
	}
	rlimit := func(name string, value int) object {
		return object{"type": name, "soft": value, "hard": value}
	}
	return object{
		"ociVersion":  "1.0.2",
		"hostname":    "sandbox",
		"annotations": annotations,
		"root":        object{"path": emptyRoot, "readonly": command.Mode == ModeRun},
		"process": object{
			"user":            object{"uid": user, "gid": user},
			"args":            command.Args,
			"cwd":             cwd,
			"env":             environment(home),
			"noNewPrivileges": true,
			"capabilities":    object{"bounding": capabilities, "effective": capabilities, "permitted": capabilities},
			"rlimits": []object{
				rlimit("RLIMIT_NPROC", command.Limits.Processes),
				rlimit("RLIMIT_NOFILE", 1024),
				rlimit("RLIMIT_CORE", 0),
			},
		},
		"mounts": mounts,
		"linux": object{
			"cgroupsPath": fmt.Sprintf("/%s%s/sandbox", cgroupPrefix, id),
			// Also reported as total memory inside the sandbox.
			"resources":   object{"memory": object{"limit": command.Limits.Memory + sandboxMemory}},
			"uidMappings": mapping,
			"gidMappings": mapping,
			"namespaces": []object{
				{"type": "pid"}, {"type": "ipc"}, {"type": "uts"}, {"type": "mount"}, {"type": "network"}, {"type": "user"},
			},
		},
	}
}

func sandboxID(n int64) string {
	return strconv.FormatInt(n, 10)
}
