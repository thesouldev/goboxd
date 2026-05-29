# Architecture

## What I wanted

A simple architecture where adding a new language doesn't mean changing Go code. Clean separation between HTTP handling and code execution.

## What I built

A 4-package Go app with a YAML-driven language registry:

```
Client → HTTP Handler → Executor → OS (compile/run) → Response
```

## How a request flows

1. Client sends `POST /run` with `{"language": "python", "code": "print(1)"}`
2. Handler validates the request (method, JSON, required fields, language support)
3. Executor writes the code to a temp folder
4. If it's a compiled language — compiles first
5. Runs the program, captures stdout and stderr
6. Cleans up the temp folder
7. Returns the output as JSON

## How I organized the code

```
cmd/goboxd/main.go     → starts the server, loads config
internal/
  models/run.go        → RunRequest and RunResponse structs
  handlers/health.go   → GET /healthz (is the process alive?)
  handlers/ready.go    → GET /readyz (are all runtimes installed?)
  handlers/run.go      → POST /run (execute code)
  executor/executor.go → the actual code runner
languages.yaml         → which languages are supported and how to run them
```

I used Go's `internal/` directory so these packages stay private to the module.

## Key decisions I made

- **No framework** — Go's `net/http` is enough for three routes. I didn't want to add dependencies for something this simple.
- **YAML config** — I wanted adding a language to be a config change, not a code change. This was a deliberate architecture choice.
- **Temp dirs per request** — each execution gets its own folder. No collisions between concurrent requests, automatic cleanup with `defer`.
- **Timeouts** — 10 seconds default. Infinite loops get killed (exit code 124, same as Unix `timeout`).
- **Graceful shutdown** — the server finishes in-flight requests before stopping. I used AI to help me get the signal handling pattern right.

## What I didn't build

- **No sandboxing** — code runs inside Docker but isn't further isolated. nsjail is in the image for a future upgrade.
- **No database** — completely stateless. Nothing is stored.
- **No auth** — meant to run behind a proxy or in a private network.

## The three endpoints

| Endpoint | Purpose | When to use |
|----------|---------|-------------|
| `GET /healthz` | Is the server alive? | Liveness probe |
| `GET /readyz` | Are all runtimes installed? | Readiness probe |
| `POST /run` | Run some code | The actual feature |
