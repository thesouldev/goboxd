# Architecture

goboxd is stateless. Each request contains all of its input, and no data is kept after the response.

| Package | Responsibility |
|---|---|
| `internal/api` | Authentication, request validation, JSON encoding |
| `internal/engine` | Compile and test execution, verdicts |
| `internal/scheduler` | CPU slot and memory allocation, load shedding |
| `internal/sandbox` | gVisor execution, limits, cleanup |
| `internal/language` | Loading of `toolchains/*/language.yaml` |

## Command execution

1. The scheduler allocates a CPU slot and the command's memory in FIFO order. One request can use at most half of the slots.
2. The first command of a request creates the workspace, a 64 MB tmpfs, and writes the request's files.
3. A cgroup is created and `runsc` starts in it. Each compile and each test uses a new sandbox.
4. CPU time is sampled every 10 ms. The cgroup is killed when a limit is exceeded.
5. The exit code and cgroup counters are read, and the sandbox is deleted.

Verdicts are derived from the exit code, the timer and the cgroup counters. Program output is never parsed.

Tests of a request can run concurrently. The compile step writes to the workspace. Test runs access it through an in-memory overlay, so their writes are isolated and discarded.

## File systems

All toolchains are stored in one read-only EROFS image, `rootfs.erofs`, which is the root file system of every sandbox. The goboxd container's own files are not visible.

goboxd does not open workspace files after untrusted code has started. Results are returned through stdout and stderr only.
