# goboxd

A Go HTTP service that runs untrusted code inside nsjail sandboxes and returns per-test results. Built for the goboxd hackathon at Paradox 2026.

## Stage 1 scope

Two languages working end-to-end: Python 3 (interpreted) and C++ (compiled). One HTTP endpoint for code execution (`POST /run`), one for liveness (`GET /healthz`). Runs in Docker.

## How to run

Prerequisites: Docker and Docker Compose.

```sh
docker compose up --build
```

Service starts on `localhost:8080`. Test it:

```sh
curl http://localhost:8080/healthz
```

Send a Python program:

```sh
curl -X POST http://localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"py3","source":"print(1)","tests":[{"expected_stdout":"1\n"}]}'
```

Send a C++ program:

```sh
curl -X POST http://localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"cpp","source":"#include <iostream>\nint main(){ std::cout << 1 << std::endl; }","tests":[{"expected_stdout":"1\n"}]}'
```

## How to test

Unit tests (no Docker needed):

```sh
make test
```

Integration tests (starts Docker, runs end-to-end requests, tears down):

```sh
make integration
```

## Framework choice

`net/http` from the standard library. Two endpoints don't need routing middleware or request binding. Keeping it to stdlib makes the code easier to audit and avoids dependency management for Stage 1.

## Makefile targets

| Target | What it does |
|--------|-------------|
| `make build` | Compile the Go binary to `bin/goboxd` |
| `make run` | Run the service locally (needs nsjail on host) |
| `make test` | Run unit tests |
| `make integration` | Build Docker image, run integration tests, clean up |
| `make load` | Run load test with `hey` against a running instance |
| `make docker-build` | Build the Docker image |
| `make docker-run` | Run the Docker image with `--privileged` |
| `make lint` | Run `go vet` |
| `make clean` | Remove build artifacts |

## Project structure

```
cmd/goboxd/         Entry point (main.go)
internal/
  api/              HTTP handlers, request/response models, validation
  runner/           Build and test orchestration, workspace lifecycle
  language/         Language definitions, registry
  sandbox/          nsjail command construction
  config/           Runtime configuration (port, jail root, limits)
  validate/         Filename and flag validators
tests/
  integration/      End-to-end HTTP tests
docs/               Detailed documentation (see below)
```

## Documentation

- [API specification](docs/api.md) — request/response formats, error codes, examples
- [Architecture](docs/architecture.md) — request flow, package responsibilities, extension points
- [Languages](docs/languages.md) — supported languages, configuration, flag allow-lists
- [Security](docs/security.md) — the seven security holes and how each is addressed
- [Benchmarks](docs/benchmarks.md) — baseline latency measurements, Stage 3 plan
- [AI usage log](docs/ai/prompts.md) — every non-trivial AI interaction logged
- [Design evolution](docs/ai/plan-evolution.md) — how the design changed over time
- [ADRs](docs/ai/adrs.md) — architectural decision records
- [Patterns](docs/ai/patterns.md) — reusable Go patterns discovered during development
- [Issues](docs/ai/issues.md) — problems we spent significant time on
- [Postmortem](docs/ai/postmortem.md) — what we'd do differently

## Environment variables

| Variable | Default | Purpose |
|----------|---------|---------|
| `GOBOXD_PORT` | `8080` | HTTP server port |
| `GOBOXD_JAIL_ROOT` | `/tmp/goboxd` | Root directory for per-request workspaces |

## Security holes closed (Stage 1)

| # | Hole | Status | Location |
|---|------|--------|----------|
| 1 | Path traversal via filename | Closed | `internal/validate/filename.go` |
| 2 | Shell-style directory commands | Closed | `internal/runner/workspace.go` |
| 3 | Compiler-flag injection | Closed | `internal/validate/flags.go` |
| 4 | No request size limits | Closed | `internal/api/handlers.go`, `internal/runner/output.go` |
| 5 | UID collisions under load | Closed | `internal/runner/workspace.go` |
| 6 | Unbounded child output | Closed | `internal/runner/output.go` |
| 7 | Stale jail directories | Partial | `internal/runner/runner.go` (defer cleanup; startup sweep planned) |

Details in [docs/security.md](docs/security.md).
