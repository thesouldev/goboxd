# goboxd

A Go HTTP service that executes untrusted code inside nsjail sandboxes and compares output against test cases.

## Why chi

chi is a lightweight router built on stdlib `net/http` with zero external dependencies beyond itself. It provides middleware composition (recovery, request ID) without the overhead or API lock-in of full frameworks.

## Run

```bash
docker build -t goboxd .
docker run --privileged -p 8080:8080 goboxd
```

Or with docker-compose:

```bash
docker-compose up
```

## Documentation

- [API contract](docs/api.md)
- [Language registry](docs/languages.md)
- [Security holes closed](docs/security.md)
- [Benchmarks](docs/benchmarks.md)
- [Architecture](docs/architecture.md)

## Security holes closed

| # | Hole | Fix location |
|---|------|-------------|
| 1 | Path traversal via filename | `internal/security/security.go:17-42` |
| 2 | Shell-style directory commands | `internal/runner/runner.go:72,82` |
| 3 | Compiler-flag injection | `internal/security/security.go:45-68` |
| 4 | No request size limits | `internal/api/handlers.go:96` |
| 5 | UID collisions under load | `internal/runner/runner.go:47-60` |
| 6 | Unbounded child output | `internal/runner/runner.go:148-155` |
| 7 | Stale jail directories | `internal/runner/runner.go:63-80` |

## Add a new language

Add to `config/languages.yaml`:

```yaml
  - id: swift
    name: Swift
    source_filename: solution.swift
    run:
      cmd: /usr/bin/swift
      args: ["{{source}}"]
      limits:
        wall_time_s: 9
        memory_kb: 102400
        max_processes: 100
```

Install the runtime in the Dockerfile. Restart. No Go changes needed.
