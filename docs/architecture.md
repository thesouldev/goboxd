# Architecture

This document describes how goboxd is structured and how a request flows through the system.

---

## Request lifecycle

```
Client
  │  POST /run  (JSON body)
  ▼
chi Router
  ├── bodySizeLimiter (http.MaxBytesReader)          ← security fix #4
  ├── RequestID middleware
  └── requestLogger (structured JSON)
        │
        ▼
  run handler (internal/api/run.go)
        │
        ├── JSON decode + field validation
        ├── language registry lookup
        ├── validateFilename()                        ← security fix #1
        ├── filterFlags()                             ← security fix #3
        │
        ▼
  worker.Pool.Submit()                               ← blocks if cap reached, never drops
        │
        ▼  (goroutine)
  runner.Execute()  (internal/runner/runner.go)
        │
        ├── os.MkdirTemp(jailDir, "job-")            ← security fix #5
        ├── defer os.RemoveAll(scratchDir)            ← security fix #7
        ├── os.WriteFile(srcPath, source)             ← security fix #2
        │
        ├── [build step, compiled languages only]
        │     └── sandbox.Run() → nsjail build
        │           └── limitedBuffer on stdout/stderr ← security fix #6
        │
        └── [for each test]
              └── sandbox.Run() → nsjail run
                    ├── stdin piped in
                    ├── limitedBuffer on stdout/stderr ← security fix #6
                    └── classify(result, expected) → TestResult
        │
        ▼
  RunResult written back through buffered channel
        │
        ▼
  handler writes JSON response (always 200)
```

---

## Package structure

```
cmd/goboxd/main.go       Entry point. Config load, startup probes, HTTP server, graceful shutdown.

internal/config/
  config.go              ServerConfig: daemon settings (YAML + env override).
  language.go            Language registry types and YAML loader.
                         Limits.Merge() enforces "tighten only" for per-request overrides.
  validate.go            ValidateStartup(): probes nsjail + language runtimes.
                         Called at startup and on each /readyz request.

internal/api/
  handler.go             NewRouter(): chi router, middleware chain, route registration.
  run.go                 POST /run: validates request, dispatches to pool, writes response.
                         validateFilename() and filterFlags() live here.
  health.go              GET /healthz, /readyz, /info.

internal/sandbox/
  nsjail.go              Builds and executes the nsjail command. limitedBuffer for output.
                         ResolvePath() for safe path joining.
  limits.go              MergeWithCap(): per-request limit override with cap enforcement.
  cleanup.go             SweepOrphans(): removes stale scratch dirs at startup.

internal/runner/
  runner.go              Execute(): full build+test loop. All security fixes applied here.

internal/worker/pool.go  Bounded semaphore pool. Blocks callers when full.

internal/stats/stats.go  Atomic counters for /info stats.

languages/languages.yaml The complete language registry. Only file that needs editing to add a language.
```

---

## Concurrency model

The worker pool (`internal/worker/pool.go`) uses a buffered channel as a semaphore:

```go
sem := make(chan struct{}, maxConcurrentJobs)
```

`Submit()` sends to acquire a slot and the goroutine receives to release on return. If the channel is full, `Submit()` blocks in a `select` until a slot opens or the request context is cancelled. At most `MaxConcurrentJobs` nsjail processes run simultaneously. No request is ever dropped — excess requests queue in goroutines.

---

## Language registry

`languages/languages.yaml` is the single source of truth. At startup, `LoadRegistry()` reads and validates it. Each entry specifies source/artifact filenames, an optional build step, a run step, resource limits, a flag allowlist, and a smoke probe. The `{{source}}`, `{{artifact}}`, `{{flags}}` template system decouples language config from Go code — adding a language requires only a YAML block and a Dockerfile install line.

---

## Security model

goboxd delegates isolation to nsjail, which uses Linux namespaces (PID, network, mount) and cgroups (CPU, memory, I/O). goboxd's own responsibility is to validate inputs before reaching nsjail and to clean up after every job. See `docs/security.md` for the full audit.

---

## Configuration

Configured via a YAML file (`-config` flag) and environment variables. Env vars override YAML; YAML overrides built-in defaults.

| Setting | Default | Description |
|---------|---------|-------------|
| `GOBOXD_PORT` | 8080 | HTTP listen port |
| `GOBOXD_MAX_CONCURRENT_JOBS` | `runtime.NumCPU()` | Concurrency cap |
| `GOBOXD_NSJAIL_PATH` | `/usr/local/bin/nsjail` | nsjail binary |
| `GOBOXD_JAIL_DIR` | `/tmp/goboxd-jails` | Scratch directory parent |
| `GOBOXD_LANGUAGES_FILE` | `/etc/goboxd/languages.yaml` | Language registry |
| `GOBOXD_LOG_FORMAT` | `json` | `json` or `text` |
