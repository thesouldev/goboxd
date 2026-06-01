# Milestone 2

Milestone 2 adds the first HTTP behavior for goboxd. It keeps the service focused on liveness only; `/run`, request parsing, validation, language execution, sandboxing, Docker, and tests remain for later milestones.

## What Was Added

- `cmd/goboxd/main.go` now starts an HTTP server instead of only printing config values.
- `internal/api/server.go` defines a small `Server` type that owns the HTTP mux and starts `net/http`.
- `internal/api/handlers.go` adds `GET /healthz`.
- `internal/api/response.go` adds a JSON response helper.
- Request logging now writes method, path, status code, and duration to stdout.

## Health Check

`GET /healthz` returns HTTP 200 with:

```json
{"status":"ok"}
```

The health check is intentionally cheap. It only proves the Go process and HTTP server are alive; it does not check compilers, nsjail, workspaces, Docker, or language execution.

## HTTP Framework Choice

Milestone 2 uses Go's standard `net/http` package. The Stage 1 API surface is small, so the standard library keeps the prototype simple and easy to audit.

## Verification

The expected Milestone 2 checks are:

```sh
make build
make test
make run
curl -i http://localhost:8080/healthz
```

The `curl` request should return HTTP 200 and a JSON body with status `ok`.
