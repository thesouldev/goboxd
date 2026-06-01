# Milestone 3

Milestone 3 defines the first `/run` API contracts and request decoding behavior. It does not execute code yet; language lookup, filename validation, flag validation, resource-limit validation, workspaces, sandboxing, and runner behavior remain for later milestones.

## What Was Added

- `POST /run` is now registered in the HTTP server.
- `internal/api/request.go` defines the Stage 1 request model:
  - `RunRequest`
  - `StepOptions`
  - `LimitOverrides`
  - `RunTestRequest`
- `internal/api/response.go` defines the Stage 1 run response model:
  - `RunResponse`
  - `BuildResult`
  - `TestResult`
- `internal/api/errors.go` defines a JSON error response shape with stable error codes and readable messages.
- `/run` now applies a request body size limit before JSON decoding.
- JSON decoding rejects malformed JSON, unknown fields, multiple JSON objects in one body, and invalid field types.
- Non-POST `/run` requests return a JSON `method_not_allowed` error.
- Basic required fields are checked before any later execution work:
  - `language`
  - `source`
  - at least one `tests` entry
  - `expected_stdout` on every test

## Current `/run` Behavior

Invalid JSON or invalid request shape returns HTTP 400 with:

```json
{
  "error": {
    "code": "bad_json",
    "message": "request body must be valid JSON"
  }
}
```

Oversized request bodies return HTTP 413 with error code `request_too_large`.

Valid request bodies currently return HTTP 501 with error code `not_implemented`. This is intentional for Milestone 3 because execution starts in later milestones.

## Temporary Boundary

Milestone 3 only proves that the API layer can safely accept and decode `/run` requests. It does not check whether the language exists, validate filenames or flags, create workspaces, run nsjail, or compare outputs.

## Verification

The expected Milestone 3 checks are:

```sh
make build
make test
make lint
```

Manual checks:

```sh
make run
curl -i http://localhost:8080/healthz
curl -i -X POST http://localhost:8080/run -d '{'
curl -i -X POST http://localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"py3","source":"print(\"hi\")","tests":[{"expected_stdout":"hi\n"}]}'
```

The bad JSON request should return HTTP 400. The valid JSON request should return HTTP 501 until the runner is implemented.
