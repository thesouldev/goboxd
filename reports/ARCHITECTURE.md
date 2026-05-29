# Architecture

## What we asked for

A simple, clean architecture where adding a new language doesn't require changing Go code.

## What we got

A 4-package Go app with a YAML-driven language registry:

```
Client → HTTP Handler → Executor → OS (compile/run) → Response
```

## How a request flows

1. Client sends `POST /run` with `{"language": "python", "code": "print(1)"}`
2. Handler validates the request (is it POST? is the JSON valid? is the language supported?)
3. Executor writes the code to a temp folder
4. If it's a compiled language — compiles it first
5. Runs the program, captures stdout and stderr
6. Cleans up the temp folder
7. Returns the output as JSON

## How the code is organized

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

## What we did

- **No framework** — just Go's built-in `net/http`. Two routes don't need a framework.
- **YAML config** — languages live in a config file, not in Go code. Adding Ruby is 3 lines of YAML.
- **Temp dirs** — each request gets its own folder. No collisions, automatic cleanup.
- **Timeouts** — programs get 10 seconds by default. Infinite loops get killed (exit code 124).
- **Graceful shutdown** — the server finishes in-flight requests before stopping.

## What we didn't do

- **No sandboxing** — code runs inside Docker but isn't isolated beyond that. A bad program could read env vars or eat all the memory.
- **No database** — completely stateless. Nothing is stored.
- **No WebSockets** — you send code, you get output. No streaming.
- **No auth** — anyone who can reach the port can run code. Put it behind a proxy.

## The three endpoints

| Endpoint | Purpose | When to use |
|----------|---------|-------------|
| `GET /healthz` | Is the server alive? | Kubernetes liveness probe |
| `GET /readyz` | Are all runtimes installed? | Kubernetes readiness probe |
| `POST /run` | Run some code | The actual feature |
