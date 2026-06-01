# Architecture

## Overview

goboxd is a stateless HTTP service that receives code execution requests, runs them inside nsjail sandboxes, and returns structured results.

## Request flow

```
Client → HTTP Handler → Validation → Semaphore Queue → Jail Setup → Build (optional) → Run Tests → Cleanup → Response
```

## Components

### internal/api

HTTP handlers for all endpoints. Validates requests, coordinates execution, formats responses.

### internal/config

Loads and validates `config/languages.yaml`. Provides a `Registry` of language definitions indexed by ID.

### internal/security

Filename validation (path traversal prevention) and compiler flag allow-listing.

### internal/runner

Creates jail directories, invokes nsjail with appropriate arguments, captures output with size limits, determines execution status.

### internal/concurrency

Channel-based semaphore that bounds concurrent nsjail invocations. Requests queue when all slots are occupied.

## Key design decisions

1. **chi router** — lightweight, stdlib-compatible, provides middleware (recovery, real IP) without framework lock-in.
2. **YAML config** — languages are data, not code. Adding a language never requires recompilation.
3. **Blocking queue over 503** — under load, requests wait rather than fail. Better UX for burst traffic.
4. **Structured logging** — JSON lines via `log/slog` for machine-parseable observability.
5. **Multi-stage Docker build** — nsjail compiled from source (pinned tag), Go binary statically linked, runtime image minimal.

## Concurrency model

```
                    ┌─────────────────┐
Request ──────────► │  Semaphore (N)  │ ──────► nsjail process
Request ──────────► │  ch <- struct{} │ ──────► nsjail process
Request ──────────► │                 │ (waits)
                    └─────────────────┘
```

N = `GOBOXD_MAX_JOBS` env var, defaults to `runtime.NumCPU()`.

## Security layers

1. Input validation (filenames, flags, sizes) at HTTP layer
2. nsjail namespace isolation (PID, network, mount, user)
3. Resource limits (time, memory, processes, file size) via nsjail rlimits
4. Output truncation (4 MiB cap on stdout/stderr)
5. Unique jail directories (atomic counter + random)
6. Deterministic cleanup (defer + startup sweep)
