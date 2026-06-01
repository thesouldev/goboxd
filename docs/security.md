# Security

This document describes the seven security holes identified in the reference implementation and how goboxd addresses each.

---

## Hole 1: Path traversal via filename

**The problem:** The reference joins the jail directory with a client-supplied filename using string concatenation and writes the file with no validation. A request with `source_filename: "../../etc/passwd"` writes outside the jail directory.

**Our fix:** Strict filename validation in `internal/validate/filename.go`.

Rules enforced:
- Must be a single path component (no `/` or `\` characters).
- Must not start with `.` (prevents hidden files and `..` traversal).
- Must not be `.` or `..`.
- Must match `^[a-zA-Z0-9._-]{1,128}$` (conservative character set).
- Max length 128 characters.

Any filename that fails validation returns HTTP 400 with error code `invalid_filename`. The file is never created.

**Where:** [`internal/validate/filename.go`](../internal/validate/filename.go), called from [`internal/api/handlers.go`](../internal/api/handlers.go).

**Tests:** [`internal/validate/filename_test.go`](../internal/validate/filename_test.go) covers: empty strings, `.`, `..`, `../etc/passwd`, `.bashrc`, absolute paths, names with `/`, names exceeding 128 chars, and valid names with dashes, underscores, and dots.

---

## Hole 2: Shell-style directory commands

**The problem:** The reference creates and deletes directories by formatting shell command strings (`os.system(f"mkdir -p {path}")`) and running them through a shell. This is vulnerable to shell injection if the path contains special characters.

**Our fix:** All directory operations use Go's `os` package directly:
- `os.MkdirTemp()` for workspace creation (in `internal/runner/workspace.go`).
- `os.RemoveAll()` for workspace cleanup.
- `os.WriteFile()` for writing source files.
- `os.MkdirAll()` for creating the jail root at startup.

No shell is ever invoked for filesystem operations. Commands executed inside nsjail use `exec.Command()` with argument arrays, not shell strings.

**Where:** [`internal/runner/workspace.go`](../internal/runner/workspace.go) for directory lifecycle. [`internal/runner/command.go`](../internal/runner/command.go) for command execution.

---

## Hole 3: Compiler-flag injection

**The problem:** The reference appends arbitrary client-supplied args to `gcc`, `g++`, and `javac`. Flags like `-fplugin=...`, `-x c`, `-B...`, `--specs=...`, `-Wl,...`, and `@response_file` can cause compile-time code execution or read arbitrary files.

**Our fix:** Per-language exact flag allow-list in `internal/validate/flags.go`.

For C++ in Stage 1, the allowed flags are:
```
-O0, -O1, -O2, -O3, -Wall, -Wextra, -std=c++17, -std=c++20
```

Every flag in `build.flags` is checked against this list. Any flag not in the list returns HTTP 400 with error code `disallowed_flag`. We use exact string matching, not pattern matching, to avoid regex bypass attacks.

**Where:** [`internal/validate/flags.go`](../internal/validate/flags.go), called from [`internal/api/handlers.go`](../internal/api/handlers.go).

**Tests:** [`internal/validate/flags_test.go`](../internal/validate/flags_test.go) covers: all allowed flags individually, disallowed flags (`-fplugin=evil.so`, `-x c`, `--specs=...`), empty flag lists, and mixed allowed/disallowed lists.

---

## Hole 4: No request size limits

**The problem:** Source size, test count, per-test stdin and expected_stdout, and captured stdout/stderr are all unbounded. A malicious request with a 1 GB source string or 10,000 tests can exhaust server memory.

**Our fix:** Limits enforced at multiple layers:

| Limit | Value | Enforced in |
|-------|-------|-------------|
| Request body | Checked via `Content-Length` + `io.LimitReader` | `internal/api/handlers.go` |
| Source size | 256 KiB | `internal/api/handlers.go` |
| Test count | 50 | `internal/api/handlers.go` |
| Per-test stdin | 64 KiB | `internal/api/handlers.go` |
| Per-test expected_stdout | 64 KiB | `internal/api/handlers.go` |
| Captured stdout | 64 KiB | `internal/runner/output.go` (cappedBuffer) |
| Captured stderr | 64 KiB | `internal/runner/output.go` (cappedBuffer) |

Request-level limits are checked before any execution starts. Output limits are enforced at the `io.Writer` level during execution, so a runaway program can't exhaust memory by writing to stdout.

**Where:** [`internal/api/handlers.go`](../internal/api/handlers.go) for request validation. [`internal/runner/output.go`](../internal/runner/output.go) for output capping.

---

## Hole 5: UID collisions under load

**The problem:** The reference picks a UID from a 30k-wide range and retries three times on collision. Under high concurrency, this can fail or produce directory name collisions.

**Our fix:** Unique workspace directories using `os.MkdirTemp()` in `internal/runner/workspace.go`. This function creates a directory with a unique name guaranteed by the OS, using the pattern `run-*` under the jail root. No UID is involved; directory uniqueness is handled by the kernel's temp file mechanism.

Each request gets its own workspace. Workspaces are never reused. The directory name includes a random suffix generated by the OS, eliminating collision risk entirely.

**Where:** [`internal/runner/workspace.go`](../internal/runner/workspace.go), `NewWorkspace()` function.

---

## Hole 6: Unbounded child output

**The problem:** Reading the full child stdout into memory lets a runaway program OOM the host. A program that prints in a loop can generate gigabytes of output.

**Our fix:** `cappedBuffer` in `internal/runner/output.go`. This is a custom `io.Writer` that tracks bytes written and silently drops writes after reaching the cap (64 KiB by default). The subprocess doesn't receive an error; it continues writing, but the buffer stops growing.

```go
type cappedBuffer struct {
    buf     bytes.Buffer
    cap     int
    written int
}
```

The `Write()` method accepts data up to `cap` bytes total, then returns `len(p), nil` for all subsequent writes (subprocess doesn't see an error, but output beyond the cap is discarded).

**Where:** [`internal/runner/output.go`](../internal/runner/output.go). Used in [`internal/runner/command.go`](../internal/runner/command.go) as the `Stdout` and `Stderr` writers for `exec.Cmd`.

**Tests:** [`internal/runner/output_test.go`](../internal/runner/output_test.go) covers: zero cap, exact cap, over-cap, multiple writes across the boundary, and negative cap.

---

## Hole 7: Stale jail directories

**The problem:** A panic between workspace creation and cleanup leaks the directory. If the service crashes or a goroutine panics after creating a workspace but before `os.RemoveAll()` runs, the directory stays on disk indefinitely.

**Our fix:** Two mechanisms:

1. **Deferred cleanup:** `defer` is used immediately after workspace creation in `internal/runner/runner.go`. Go's `defer` runs on every exit path: normal return, early error return, and panic recovery. The cleanup function also handles the case where cleanup itself fails (preserves the original error).

```go
workspace, err := NewWorkspace(r.JailRoot)
if err != nil {
    return Result{}, &WorkspaceError{Err: err}
}
defer func() {
    cleanupErr := workspace.Cleanup()
    if cleanupErr == nil {
        return
    }
    if err == nil {
        err = &WorkspaceError{Err: cleanupErr}
        return
    }
    err = fmt.Errorf("%w; cleanup failed: %v", err, cleanupErr)
}()
```

2. **Startup sweep:** The jail root directory (`/tmp/goboxd`) is created at startup with `os.MkdirAll()`. A startup sweep of orphaned directories older than a configurable threshold would be the next step. In Stage 1, the `defer` mechanism handles the common case; a startup sweep is planned for Stage 2.

**Where:** [`internal/runner/runner.go`](../internal/runner/runner.go), `Run()` method. Cleanup logic at lines 142-154.

---

## Summary

| Hole | Status | Fix location |
|------|--------|-------------|
| 1. Path traversal | Closed | `validate/filename.go` |
| 2. Shell commands | Closed | `runner/workspace.go`, `runner/command.go` |
| 3. Flag injection | Closed | `validate/flags.go` |
| 4. No size limits | Closed | `api/handlers.go`, `runner/output.go` |
| 5. UID collisions | Closed | `runner/workspace.go` |
| 6. Unbounded output | Closed | `runner/output.go` |
| 7. Stale directories | Partially closed | `runner/runner.go` (defer); startup sweep planned |

**6 of 7 holes fully closed.** Hole 7 is partially closed: the `defer` pattern prevents leaks on normal error paths and panics, but a startup sweep for crash-orphaned directories is not yet implemented.
