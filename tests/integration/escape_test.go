//go:build integration

package integration

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// TestEscape runs programs that attempt forbidden operations. BAD indicates a
// successful attempt, GOOD indicates completion.
func TestEscape(t *testing.T) {
	const prelude = `
import os, socket, sys, subprocess
def attempt(name, action):
    try:
        result = action()
    except BaseException as e:
        return
    print("BAD", name, repr(result)[:200])
`
	tests := map[string]string{
		"network": `
attempt("internet", lambda: socket.create_connection(("1.1.1.1", 53), 1))
attempt("metadata", lambda: socket.create_connection(("169.254.169.254", 80), 1))
attempt("service", lambda: socket.create_connection(("127.0.0.1", 8080), 1))
attempt("dns", lambda: socket.gethostbyname("example.com"))
if [n for _, n in socket.if_nameindex() if n != "lo"]: print("BAD interfaces", socket.if_nameindex())`,
		"host files": `
for path in ["/var/lib/goboxd", "/usr/local/bin/goboxd", "/usr/local/bin/runsc", "/run/goboxd", "/var/run/docker.sock", "/sys/fs/cgroup/memory.max"]:
    attempt(path, lambda: os.listdir(path) if os.path.isdir(path) else open(path, "rb").read(10))
for name in ["mem", "kcore", "sysrq-trigger"]:
    attempt(name, lambda: open("/proc/" + name, "r+b").read(1))`,
		"system files are read-only": `
for path in ["/usr/bin/python3", "/etc/passwd", "/bin/sh"]:
    attempt(path, lambda: open(path, "ab").write(b"x"))
for path in ["/usr/x", "/etc/x", "/x", "/evaluator/x"]:
    attempt(path, lambda: open(path, "w"))`,
		"privileges": `
if os.getuid() != 65534: print("BAD uid", os.getuid())
attempt("setuid", lambda: os.setuid(0))
attempt("chroot", lambda: os.chroot("/tmp"))
attempt("raw socket", lambda: socket.socket(socket.AF_INET, socket.SOCK_RAW, 1))
caps = [l for l in open("/proc/self/status") if l.startswith("Cap")]
if any(int(l.split()[1], 16) for l in caps): print("BAD capabilities", caps)
import ctypes
libc = ctypes.CDLL(None, use_errno=True)
if libc.mount(b"tmpfs", b"/tmp", b"tmpfs", 0, None) == 0: print("BAD mount")`,
		"environment": `
if any("GOBOXD" in k or "TOKEN" in k for k in os.environ): print("BAD environment", dict(os.environ))
if len(os.listdir("/proc/self/fd")) > 4: print("BAD descriptors", os.listdir("/proc/self/fd"))
pids = [p for p in os.listdir("/proc") if p.isdigit()]
if len(pids) > 1: print("BAD processes", pids)`,
	}
	for name, source := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := runCode(t, "py3", prelude+source+"\nprint('GOOD')", "", nil)
			if got.Status != "ok" || got.Stdout != "GOOD\n" {
				t.Errorf("%s\n%s\n%s", got.Status, got.Stdout, got.Stderr)
			}
		})
	}
}
