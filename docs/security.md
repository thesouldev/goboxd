# Security

Untrusted code runs in a dedicated gVisor sandbox per command. This document lists the required container privileges, the sandbox restrictions and the known limitations.

## Container settings

Privileged mode is not required. Required settings:

- the capabilities `SYS_ADMIN`, `SETUID`, `SETGID`, `SETFCAP` and `CHOWN`
- a writable cgroup v2 mount, for per-sandbox limits
- no container seccomp profile, because the default profile blocks system calls required by gVisor

gVisor applies its own seccomp filter to the processes that handle untrusted code.
