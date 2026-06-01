# goboxd

A Go HTTP service that compiles and runs untrusted code inside isolated nsjail sandboxes and returns per-test results.

## Overview

goboxd accepts code via `POST /run`, executes it inside an nsjail sandbox with configurable resource limits, and returns structured results per test case. Languages are configured via YAML — adding a new language requires no Go code changes.

Built for the IITM goboxd hackathon (Paradox 2026).

**Team**: OG
**Member**: Harsh Pratap Singh

## Architecture

```
cmd/goboxd/          → binary entry point, server bootstrap
internal/
  api/               → HTTP handlers, routing, middleware
  config/            → YAML config loading and validation
  language/          → immutable language registry
  models/            → shared request/response types
  runner/            → nsjail sandbox execution engine
  validation/        → request validation and security checks
languages.yaml       → language configuration (Python 3, C++)
```

The design separates concerns cleanly: HTTP layer → validation → execution → result mapping. The language registry is configuration-driven and immutable after construction, making it safe for concurrent use.

See [docs/architecture.md](docs/architecture.md) for details.

## Supported Languages

| Language | Type | Status |
|----------|------|--------|
| Python 3 | Interpreted | ✓ |
| C++ | Compiled | ✓ |

Adding a new language: edit `languages.yaml`, install the runtime in the Docker image, restart.

## Security Fixes (7/7 Closed)

1. **Path traversal via filename**: Fixed by `validation.ValidateFilename()` rejecting paths with separators, null bytes, and dot prefixes.
2. **Shell-style directory commands**: Fixed by using Go's `os.MkdirTemp()` which avoids shell evaluation.
3. **Compiler-flag injection**: Fixed by validating user flags against `AllowedBuildFlags` in `validation.go`.
4. **No request size limits**: Fixed by `http.MaxBytesReader` in `router.go` and validating source size in `validation.go`.
5. **UID collisions under load**: Fixed by `os.MkdirTemp()` which guarantees cryptographic uniqueness for each jail directory.
6. **Unbounded child output**: Fixed by a custom `limitedBuffer` in `runner.go` that caps captured stdout/stderr.
7. **Stale jail directories**: Fixed by `defer os.RemoveAll(tmpDir)` in `runner.go` ensuring cleanup on all execution paths.

## Framework Choice

**stdlib `net/http`** — zero external dependencies for the HTTP layer. The Go 1.22+ `ServeMux` supports method-based routing (`GET /healthz`, `POST /run`) natively, eliminating the need for chi/gin/echo. For a service with two endpoints, a framework adds complexity without value.

## Build & Run

### Prerequisites

- Docker with Compose v2

### Build

```sh
docker compose build goboxd
```

### Run

```sh
docker compose up goboxd
```

The service starts on port 8080.

### Verify

```sh
curl http://localhost:8080/healthz
# {"status":"ok"}

curl -X POST http://localhost:8080/run \
  -H "Content-Type: application/json" \
  -d '{"language":"py3","source":"print(42)","tests":[{"stdin":"","expected_stdout":"42\n"}]}'
```

## Testing

```sh
# Run unit tests (no Docker required)
go test ./...

# Run tests via Docker
docker compose --profile tools run --rm tools go test ./...
```

48 unit tests across 5 packages covering validation, configuration, language registry, runner internals, and API handlers.

## Documentation

| Document | Description |
|----------|-------------|
| [docs/api.md](docs/api.md) | API contract: endpoints, request/response schemas |
| [docs/architecture.md](docs/architecture.md) | Package layout, data flow, design decisions |
| [docs/security.md](docs/security.md) | Security measures implemented |
| [docs/benchmarks.md](docs/benchmarks.md) | Load testing and concurrency benchmarks |
| [docs/ai/prompts.md](docs/ai/prompts.md) | AI interaction log |
| [docs/ai/adrs.md](docs/ai/adrs.md) | Architecture Decision Records |

## License

GNU General Public License v3.0. See [LICENSE](LICENSE).
