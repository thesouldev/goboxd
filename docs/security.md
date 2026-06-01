# Security

Seven security holes identified and closed.

## HOLE 1 — Path traversal via filename

**File:** `internal/security/security.go:17-42`

**Fix:** Strict regex validation `^[a-zA-Z0-9_][a-zA-Z0-9_.]*$`. Rejects: path separators (`/`, `\`), parent directory (`..`), leading dots, length > 64 chars. Returns 400 `invalid_filename`.

## HOLE 2 — Shell-style directory commands

**File:** `internal/runner/runner.go:72,82`

**Fix:** All filesystem operations use `os.MkdirAll`, `os.RemoveAll`, `os.WriteFile`, and `filepath.Join` directly. Zero use of `os/exec` with `sh -c`. No shell string interpolation on paths anywhere in the codebase.

## HOLE 3 — Compiler-flag injection

**File:** `internal/security/security.go:45-68`

**Fix:** Every user-submitted flag is validated against the per-language `flag_allowlist` from YAML config. Glob patterns (e.g., `-std=*`) supported. Unknown flags rejected with 400 `disallowed_flag`.

## HOLE 4 — No request size limits

**File:** `internal/api/handlers.go:96`

**Fix:** `http.MaxBytesReader` enforces 512 KiB total body limit at the HTTP layer. Additional checks: source max 256 KiB, max 50 tests, per-test stdin/expected_stdout max 64 KiB each. At nsjail layer: `rlimit_fsize` caps file writes.

## HOLE 5 — UID collisions under load

**File:** `internal/runner/runner.go:47-60`

**Fix:** Jail directory names use atomic counter + PID + 8-char random hex suffix: `jail_{counter}_{pid}_{random}`. Guaranteed unique across concurrent requests and process restarts.

## HOLE 6 — Unbounded child output

**File:** `internal/runner/runner.go:148-155`

**Fix:** `io.LimitReader(pipe, 4*1024*1024)` caps stdout/stderr reads at 4 MiB. Truncation marker `[...output truncated]` appended when limit is hit. Never uses `io.ReadAll`.

## HOLE 7 — Stale jail directories

**File:** `internal/runner/runner.go:63-80`, `internal/api/handlers.go:175`

**Fix:** `defer os.RemoveAll(jailDir)` immediately after creation ensures cleanup even on panics. On startup, `CleanupStaleJails()` sweeps the jail base directory for directories older than 10 minutes and removes them.
