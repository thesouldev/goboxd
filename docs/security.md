# Security

goboxd runs each piece of untrusted code in its own gVisor sandbox. This page covers what the goboxd container needs for that. The service does not run code yet, and these settings are tested by `make bench`.

## Container settings

goboxd does not need privileged mode. It needs:

- the capabilities `SYS_ADMIN`, `SETUID`, `SETGID`, `SETFCAP` and `CHOWN`
- a writable cgroup v2 mount, so that each sandbox gets its own limits
- the container's default seccomp profile turned off, because it blocks calls that gVisor makes to start

gVisor installs its own, stricter seccomp filter on the processes that handle untrusted code.

## Sandbox settings

- `--directfs=false` leaves the sandbox process with no capabilities, running as `nobody`. File access goes through a separate helper.
- Sandbox users map to an unprivileged range of host users.
- `--network=none` leaves only loopback.
- `RLIMIT_NPROC` limits processes inside the sandbox. The cgroup limit alone would crash the sandbox instead of failing the program.

## User namespaces

The launcher runs as root in the container. A pod user namespace (`hostUsers: false` in Kubernetes) makes that root an unprivileged user on the node. gVisor then needs `--device-cgroup=best-effort`, because the kernel refuses device filters there. This worked in an emulated pod, with memory limits enforced. It has not been tested on a real cluster.
