# Security

This document describes the security measures implemented in goboxd. These address threats from executing untrusted code and from malicious API input.

## Implemented Measures

### 1. Filename Validation

**Location**: `internal/validation/validation.go` → `ValidateFilename()`

**Threat**: Path traversal attacks via `source_filename` or `artifact_filename` (e.g., `../../etc/passwd`).

**Implementation**:
- Reject path separators (`/`, `\`)
- Reject `.` and `..`
- Reject leading dots (hidden files)
- Reject null bytes
- Reject filenames > 255 characters
- Verify filename is unchanged after `filepath.Base(filepath.Clean(name))`

**Tests**: `TestValidateFilename_Valid`, `TestValidateFilename_Invalid` (9 cases)

---

### 2. Request Body Size Limit

**Location**: `internal/api/router.go` → `http.MaxBytesReader`

**Threat**: Denial of service via oversized request bodies.

**Implementation**: Request body is wrapped in `http.MaxBytesReader` with a configurable limit (default 512 KiB). The server also has `MaxHeaderBytes` set to 1 MiB.

---

### 3. Source Code Size Limit

**Location**: `internal/validation/validation.go`

**Threat**: Resource exhaustion from very large source files.

**Implementation**: Source string is limited to 256 KiB. Validated before any file I/O occurs.

---

### 4. Output Truncation

**Location**: `internal/runner/nsjail.go` → `limitedBuffer`, `internal/runner/runner.go` → `truncate()`

**Threat**: Memory exhaustion from programs that produce unbounded output.

**Implementation**: Two layers:
1. `limitedBuffer` caps the `exec.Command` output capture at 64 KiB + 1 byte
2. `truncate()` adds a `[truncated]` notice if output exceeds the limit

---

### 5. Safe Temporary Directories

**Location**: `internal/runner/runner.go`

**Threat**: Race conditions or unauthorized access to temp files.

**Implementation**:
- Created with `os.MkdirTemp` (kernel-assigned unique name)
- Permissions set to `0700` immediately after creation
- Source files written with `0600` permissions

---

### 6. Cleanup Guarantee

**Location**: `internal/runner/runner.go`

**Threat**: Disk space exhaustion from leaked temp directories.

**Implementation**: `defer os.RemoveAll(tmpDir)` immediately after directory creation. Runs even if the handler panics.

---

### 7. No Shell Command Construction

**Location**: `internal/runner/nsjail.go` → `buildNsjailArgs()`, `executeProcess()`

**Threat**: Command injection via crafted source filenames, flags, or language configuration.

**Implementation**:
- Commands are built as `[]string` slices, never concatenated into shell strings
- `exec.CommandContext` receives args as separate parameters
- User-provided flags are appended to the slice, never interpolated
- Template placeholders (`{source}`, `{artifact}`) use `strings.ReplaceAll` on individual slice elements

---

### 8. Safe Path Handling

**Location**: `internal/runner/runner.go`

**Threat**: Sandbox escape via path manipulation.

**Implementation**:
- All file operations use `filepath.Join(tmpDir, filename)` where filename has already been validated
- No user-controlled paths are passed to `os.Open` or similar functions without validation

---

### 9. Flag Allow-List

**Location**: `internal/validation/validation.go` → `validateFlags()`

**Threat**: Unsafe compiler/runtime flags (e.g., `-fsanitize=address`, `-include /etc/passwd`).

**Implementation**: Each language defines an explicit allow-list of permitted build and run flags. Any flag not in the list is rejected with a 400 error.

**Tests**: `TestValidateRunRequest_InvalidBuildFlag`, `TestValidateRunRequest_BuildFlagsNotAllowed`

---

### 10. UTF-8 Source Validation

**Location**: `internal/validation/validation.go`

**Threat**: Binary payloads or encoding attacks in source code.

**Implementation**: Source must be valid UTF-8 (`utf8.ValidString`).

---

### 11. Server Timeouts

**Location**: `cmd/goboxd/main.go`

**Threat**: Slow loris and connection exhaustion attacks.

**Implementation**:
- `ReadHeaderTimeout`: 10s
- `ReadTimeout`: 30s
- `WriteTimeout`: 60s
- `IdleTimeout`: 120s

---

### 12. Panic Recovery

**Location**: `internal/api/router.go` → `recoveryMiddleware`

**Threat**: Unhandled panics crashing the server.

**Implementation**: Recovery middleware catches panics and returns a 500 JSON error.

---

## nsjail Isolation

nsjail provides the core sandbox isolation:
- **PID namespace**: Process cannot see host processes
- **Mount namespace**: Restricted filesystem view
- **Network namespace**: Restricted network access
- **Resource limits**: Wall time, memory (via rlimit_as), max processes (via pids cgroup)
- **Chroot**: Restricted root filesystem

## Not Yet Implemented (Stage 3)

| Measure | Description |
|---------|-------------|
| Seccomp filtering | Restrict available syscalls |
| Network isolation | Block all network from sandbox |
| Filesystem read-only mounts | Mount system paths as read-only |
| Per-user execution | Run sandbox as unprivileged user |
| Rate limiting | Per-client request throttling |
