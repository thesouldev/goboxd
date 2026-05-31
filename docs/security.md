# Sandbox Security Hardening

Executing arbitrary user-submitted source code requires strict isolation to prevent host compromises. `goboxd` implements defense-in-depth via overlapping isolation boundaries:

## 1. Docker Runtime Hardening
Every execution job runs in a short-lived sibling Docker container deployed via the host's `docker.sock`.

- **No New Privileges**: `--security-opt no-new-privileges` prevents execution of `setuid`/`setgid` binaries to escalate to root.
- **Capability Stripping**: We drop all Linux capabilities (`--cap-drop=ALL`) and strictly allowlist only `SETUID`, `SETGID`, and `SETPCAP` necessary for `nsjail` to initialize.
- **Resource Constraints**: Hardware limits are enforced via cgroups, restricting memory to 128MB and bounding CPU cores.
- **Network Isolation**: `--network none` restricts outbound network connections to prevent DDoS attacks and lateral movement.
- **Read-Only Root**: The root file system is immutable (`--read-only`), preventing malware from persisting changes or dropping persistent backdoors.
- **Ephemeral Storage**: `/tmp` is mounted as a `tmpfs` with `noexec` and `nosuid` flags, enforcing that arbitrary downloaded scripts cannot be executed from standard temporary folders.

## 2. Process-Level Sandboxing (nsjail)
While Docker isolates the container, `nsjail` isolates the user process *within* the container. 

- **Resource Limits (rlimits)**: Hard constraints on CPU time (`5s`), Address Space (`512MB`), File Size (`16MB`), and Max Processes (`64`).
- **Namespace Cloning**: Operates with its own isolated mount and PID namespaces where appropriate, preventing access to container host files.
- **Process Isolation**: Prevents fork bombs and blocks zombie processes from exhausting container resources.

## 3. Worker-Level Defenses
The async job queue protects the overarching backend host from synchronous HTTP saturation.

- **Out-of-Band Execution**: User code is executed asynchronously, preventing "Slowloris" style connection exhaustion on the API router.
- **Stale Workspace Cleanup**: Every execution generates a uniquely identified temporary workspace (e.g., `/var/lib/goboxd/goboxd-1234`) which is unconditionally wiped via `defer os.RemoveAll()` ensuring zero disk bloat.
- **Output Truncation**: A custom `LimitedWriter` ensures standard output buffers never exceed pre-defined capacities, thwarting memory saturation via excessive output.
