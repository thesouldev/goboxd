# Architecture

> How goboxd is put together and why.

## High-Level Flow

```
Client                 Server                      Executor
  │                      │                            │
  │  POST /run           │                            │
  │  {language, code}    │                            │
  │─────────────────────>│                            │
  │                      │  validate request          │
  │                      │  (method, JSON, fields)    │
  │                      │                            │
  │                      │  Execute(ctx, lang, code)  │
  │                      │───────────────────────────>│
  │                      │                            │  mkdir temp dir
  │                      │                            │  write source file
  │                      │                            │  compile (if needed)
  │                      │                            │  run program
  │                      │                            │  capture stdout/stderr
  │                      │                            │  cleanup temp dir
  │                      │  {stdout, stderr, exit}    │
  │                      │<───────────────────────────│
  │  200 + JSON body     │                            │
  │<─────────────────────│                            │
```

## Package Layout

```
github.com/thesouldev/goboxd
├── cmd/goboxd/           → main() — wires everything together
└── internal/
    ├── models/           → data types (RunRequest, RunResponse)
    ├── handlers/         → HTTP layer (validation, routing)
    └── executor/         → business logic (compile, run, cleanup)
```

### Why `internal/`

Go's `internal/` convention makes these packages private to the module. External code can't import them, which means we can change them freely without worrying about breaking anyone.

### Dependency Direction

```
main → handlers → executor
                → models
       handlers → models
```

`models` depends on nothing. `executor` depends on `models`. `handlers` depends on both. `main` ties them together. No circular dependencies, no god packages.

## Key Design Decisions

### 1. No framework — just `net/http`

Go's standard library HTTP server is production-grade. Adding a router framework (chi, gin, gorilla) would add a dependency for two routes. Not worth it at this scale. If the API grows, switching to `chi` or similar is a 10-minute change.

### 2. Language registry as a map

```go
var languages = map[string]langConfig{
    "python": {Extension: ".py", Run: []string{"python3", "{file}"}},
    "c":      {Extension: ".c",  Compile: []string{"gcc", ...}, Run: []string{"{out}"}},
    ...
}
```

Adding a language is a 3-line change. No interfaces, no plugins, no YAML files. The registry is a simple map with command templates. The `{file}`, `{out}`, and `{dir}` placeholders get replaced at runtime.

**Why not YAML/JSON config files?** For 6 languages, code is simpler, type-safe, and easier to test. If this grows to 20+ languages, a config file might make sense.

### 3. Temp directories per request

Each `Execute()` call creates its own temp directory, writes the source file there, compiles (if needed), runs, and cleans up with `defer os.RemoveAll()`. This means:
- No file collisions between concurrent requests
- No leftover files if the process crashes (OS cleans `/tmp` eventually)
- Java's `Main.java` filename requirement works without conflicts

### 4. Timeouts at two levels

- **Context timeout** (10s default) — kills the user's program if it runs too long
- **HTTP server timeouts** (read: 15s, write: 30s, idle: 60s) — prevents slow clients from hogging connections

The context timeout is the one users will hit. Exit code `124` (same convention as the `timeout` command) signals that the program was killed.

### 5. No sandboxing (yet)

The Dockerfile builds [nsjail](https://github.com/google/nsjail) and copies it into the runtime image, but we're not using it yet. Right now, code runs with plain `os/exec` inside the Docker container.

**Why defer it?** Getting the core logic right first matters more than sandboxing. Docker already provides container-level isolation (namespaces, cgroups). Nsjail will add per-execution isolation (separate PID/network/mount namespaces, memory limits) in a future release.

### 6. Graceful shutdown

```go
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit
srv.Shutdown(ctx)
```

When the server gets SIGINT or SIGTERM, it stops accepting new connections and gives in-flight requests 10 seconds to complete. This matters for Docker/Kubernetes — containers get SIGTERM before being killed.

## Error Handling Strategy

Errors are split into two categories:

| Type | Example | How it's returned |
|------|---------|-------------------|
| **User errors** | Missing `language`, bad JSON, unsupported language | HTTP 400 + error in JSON body |
| **Execution errors** | Syntax error, runtime crash, timeout | HTTP 200 + non-zero `exit_code` + `stderr` |
| **Service errors** | Can't create temp dir, can't write file | HTTP 200 + `error` field set |

The key distinction: user input validation errors return 400. Code execution failures return 200 with the actual compiler/runtime output — because the *service* worked correctly, the *user's code* just failed.

## What's Not Here (and Why)

| Feature | Why it's absent |
|---------|-----------------|
| Authentication | Out of scope for v1 — meant to run in a trusted network or behind a reverse proxy |
| Rate limiting | Same — handled by infrastructure (nginx, cloud load balancer) |
| Persistent storage | Stateless by design — no database, no filesystem state |
| WebSocket/streaming | Not needed for short-lived code execution |
| Metrics/tracing | Future work — would add Prometheus metrics and OpenTelemetry spans |
