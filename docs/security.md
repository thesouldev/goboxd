# Security

Untrusted code runs in a dedicated gVisor sandbox per command. This document lists the required container privileges, the sandbox restrictions and the known limitations.

## Container settings

Privileged mode is not required. Required settings:

- the capabilities `SYS_ADMIN`, `SETUID`, `SETGID`, `SETFCAP` and `CHOWN`
- a writable cgroup v2 mount, for per-sandbox limits
- no container seccomp profile, because the default profile blocks system calls required by gVisor

gVisor applies its own seccomp filter to the processes that handle untrusted code.

## Sandbox settings

- `--directfs=false` runs the sandbox process as `nobody` without capabilities. A separate process handles file access.
- Sandbox users map to an unprivileged range of host users.
- `--network=none` restricts the network to loopback.
- `RLIMIT_NPROC` limits processes inside the sandbox. Reaching the cgroup limit crashes the sandbox.

## User namespaces

The launcher runs as root in the container. A pod user namespace (`hostUsers: false` in Kubernetes) makes that root an unprivileged user on the node. gVisor then needs `--device-cgroup=best-effort`, because the kernel refuses device filters there. Verified in an emulated pod including memory limits, not verified on a cluster.
