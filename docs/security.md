# Security model

This service executes hostile input. Its safety depends on running it in the supplied Linux container with `nsjail`; do not set `GOBOXD_NSJAIL_BIN` to an untrusted replacement or expose a non-sandboxed development runner to the internet.

Current controls:

- Only known language names and fixed compile/run commands are accepted.
- File names reject absolute paths, traversal, hidden path segments, and NUL bytes.
- Every execution has a fresh temporary directory, mounted as `/work` only for the sandbox.
- `nsjail` drops to an unprivileged uid/gid, creates a new network namespace, and receives time and address-space limits.
- The HTTP server limits request body size; source and output have independent limits.
- A semaphore bounds concurrent executions and returns `429` instead of admitting unlimited work.

Threats still require operational controls: place the service behind authentication and rate limiting, run a minimal patched container runtime, restrict host Docker access, collect audit logs without storing source indefinitely, and load-test before exposing it publicly. `nsjail` configuration should be reviewed for the host kernel and deployment environment.
