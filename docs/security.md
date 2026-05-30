# Security

This document lists the seven security holes identified in the reference implementation and explains exactly how each is fixed in goboxd.

---

## Hole 1 — Path traversal via filename

**Risk**: The reference joins the jail directory with a client-supplied filename without validation. Values like `../../etc/passwd` escape the jail directory on the host.

**Fix**: `internal/api/run.go` — `validateFilename()` (called before any file I/O):

- Rejects any name containing `/` or `\`.
- Rejects names starting with `.` (hidden files, including `..`).
- Rejects names where `filepath.Base(name) != name` (catches any OS-specific edge case).
- Enforces a maximum length of 128 characters.
- Rejects control characters and non-printable runes.

Additionally, `internal/sandbox/nsjail.go` — `ResolvePath()` re-validates the final joined path stays under the scratch directory using `filepath.Abs` prefix comparison.

---

## Hole 2 — Shell-style directory commands

**Risk**: The reference creates and deletes per-request directories by string-formatting shell commands (e.g. `os.system("rm -rf " + path)`). This is exploitable via path injection and unnecessary shell invocation.

**Fix**: `internal/runner/runner.go` — uses only stdlib filesystem APIs:

- `os.MkdirTemp(req.JailDir, "job-")` to create directories.
- `os.WriteFile(...)` to write the source file.
- `os.RemoveAll(scratchDir)` in a `defer` to clean up.

There is zero use of `exec.Command("sh", ...)`, `exec.Command("rm", ...)`, or `exec.Command("mkdir", ...)` anywhere in the codebase. Every path operation goes through Go's `os` and `path/filepath` packages.

---

## Hole 3 — Compiler flag injection

**Risk**: The reference appends arbitrary client-supplied flags to compiler commands. Flags like `-fplugin=evil.so`, `-x c`, `-B/evil/path`, `--specs=evil`, `-Wl,@response_file`, `@response_file` give compile-time code execution.

**Fix**: `internal/api/run.go` — `filterFlags()` and `flagAllowed()`:

- Each language step defines an explicit `flag_allowlist` in `languages/languages.yaml`.
- `filterFlags()` iterates every client-supplied flag and calls `flagAllowed()`.
- `flagAllowed()` supports exact matches and glob suffix patterns (`-std=*` matches `-std=c++17`).
- Any flag not on the list returns HTTP 400 with `code: disallowed_flag`.
- Languages with no `flag_allowlist` reject all flags.

---

## Hole 4 — No request size limits

**Risk**: Source size, test count, per-test stdin/expected sizes, and captured stdout/stderr are all unbounded. A single large request can OOM the host.

**Fix** (three layers):

1. **HTTP body limit** — `internal/api/handler.go` — `bodySizeLimiter()` wraps every request with `http.MaxBytesReader` set to `MaxSourceBytes * 4` (a generous envelope covering JSON overhead).

2. **Source size check** — `internal/api/run.go` — explicit `len(req.Source) > cfg.MaxSourceBytes` check returns 400.

3. **Test count cap** — `internal/api/run.go` — `len(req.Tests) > cfg.MaxTests` returns 400.

4. **Captured output cap** — `internal/sandbox/nsjail.go` — `limitedBuffer` captures at most `StdoutLimit` / `StderrLimit` bytes (default 1 MiB each). After the cap, further writes are discarded and a `\n[output truncated]` marker is appended.

---

## Hole 5 — UID collisions under load

**Risk**: The reference picks a UID from a 30k-wide range and retries on collision. Under load, this can collide, reuse a prior job's directory, and leak data between requests.

**Fix**: `internal/runner/runner.go`:

```go
scratchDir, err := os.MkdirTemp(req.JailDir, "job-")
```

`os.MkdirTemp` generates a unique directory name using a random suffix and the OS's `O_EXCL` flag — it never reuses a directory and never retries on a "collision" (it can't collide). The directory is process-unique, time-unique, and entropy-backed.

---

## Hole 6 — Unbounded child output

**Risk**: Reading the full child stdout into memory lets a runaway program (e.g. `while True: print("A" * 10000)`) OOM the host process.

**Fix**: `internal/sandbox/nsjail.go` — `limitedBuffer`:

- Implements `io.Writer` and is set as `cmd.Stdout` and `cmd.Stderr`.
- Accepts at most `limit` bytes (configurable, default 1 MiB).
- After the limit is reached, subsequent writes are consumed (not blocked) but discarded.
- On `Bytes()`, if truncation occurred, appends `\n[output truncated]`.

The sandbox process's stdout is never accumulated into an unbounded buffer.

---

## Hole 7 — Stale jail directories

**Risk**: A panic between directory creation and cleanup leaks the directory permanently, accumulating over time and potentially filling disk.

**Fix** (two mechanisms):

1. **Panic-safe defer** — `internal/runner/runner.go`:

   ```go
   scratchDir, err := os.MkdirTemp(...)
   // ...
   defer func() {
       os.RemoveAll(scratchDir)
   }()
   ```

   The `defer` is placed immediately after the `MkdirTemp` call. It runs on every exit path including panics (recovered by Go's runtime). The scratch directory is always cleaned up.

2. **Startup orphan sweep** — `internal/sandbox/cleanup.go` — `SweepOrphans()`:

   Called at daemon startup, it scans `JailDir` for subdirectories whose modification time is older than `OrphanMaxAgeMin` (default 10 minutes) and removes them with `os.RemoveAll`. This cleans up any directories left behind by a prior process that crashed before cleanup.
