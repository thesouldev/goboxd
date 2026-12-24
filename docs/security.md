# Security

Untrusted code runs in a dedicated gVisor sandbox per command. This document lists the required container privileges, the sandbox restrictions and the known limitations.

## Container settings

Privileged mode is not required. Required settings:

- the capabilities `SYS_ADMIN`, `SETUID`, `SETGID`, `SETFCAP` and `CHOWN`
- a writable cgroup v2 mount, for per-sandbox limits
- no container seccomp profile, because the default profile blocks system calls required by gVisor
- no AppArmor profile (`apparmor=unconfined`) on hosts with AppArmor, because the default profile denies mounts

gVisor applies its own seccomp filter to the processes that handle untrusted code.

## Sandbox settings

- `--directfs=false` runs the sandbox process as `nobody` without capabilities. A separate process handles file access.
- Sandbox users map to an unprivileged range of host users.
- `--network=none` restricts the network to loopback.
- `RLIMIT_NPROC` limits processes inside the sandbox. Reaching the cgroup limit crashes the sandbox.

## User namespaces

The launcher runs as root in the container. A pod user namespace (`hostUsers: false` in Kubernetes) makes that root an unprivileged user on the node. gVisor then needs `--device-cgroup=best-effort`, because the kernel refuses device filters there. Verified in an emulated pod including memory limits, not verified on a cluster.

## Sandbox restrictions

| Resource | Access |
|---|---|
| Network | Loopback only |
| Files | Reads the toolchains. Writes to `/work`, `/tmp` and `/dev/shm`, in memory and counted against its limit |
| Users | UID 65534 without capabilities. Evaluator scripts run as root inside their sandbox |
| Environment | `PATH`, `HOME` and `LANG` |
| Other sandboxes | Not visible. Each request uses separate host user IDs |

`tests/integration/escape_test.go` verifies these restrictions.

## Deployment requirements

A gVisor vulnerability could give an attacker access to the container as an unprivileged user. The container holds `CAP_SYS_ADMIN`, so the deployment must limit the impact:

- dedicated nodes without other workloads
- no service account token and no additional secrets
- all egress blocked, including the cloud metadata address
- ingress restricted to the client application, with TLS outside the cluster
- regular updates of the gVisor version pinned in the `Dockerfile`

## Known limitations

- Side-channel attacks through shared CPU caches are not prevented.
- There is no per-client rate limit. Programs that sleep occupy a slot until the wall time limit.
- The integrity of evaluation scores depends on the evaluator script. See [evaluators.md](evaluators.md).
