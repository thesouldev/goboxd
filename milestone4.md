# Milestone 4

Milestone 4 adds request validation before any execution or workspace work begins. Valid `/run` requests still return the Milestone 3 `501 not_implemented` response until the language registry and runner are added later.

## What Was Added

- `internal/validate/filename.go` now validates safe single-component filenames.
- `internal/validate/flags.go` now validates Stage 1 C++ build flags and resource limit overrides.
- `/run` now validates:
  - source size
  - test count
  - stdin size per test
  - expected stdout size per test
  - optional `source_filename`
  - optional `artifact_filename`
  - C++ build flags
  - run flags
  - build and run limit overrides
- `internal/api/errors.go` now includes Milestone 4 request error codes:
  - `source_too_large`
  - `too_many_tests`
  - `stdin_too_large`
  - `expected_stdout_too_large`
  - `invalid_filename`
  - `disallowed_flag`
  - `limit_out_of_range`
- Unit tests were added for filename validation, C++ build flag validation, limit override validation, and API-level request validation.

## Filename Rules

Filenames must:

- be non-empty
- be a single path component
- not contain `/` or `\`
- not be `.` or `..`
- not start with `.`
- be at most 128 bytes
- contain only letters, digits, `_`, `-`, and `.`

## Flag Rules

Stage 1 allows C++ build flags only. The allow-list is:

- `-O0`
- `-O1`
- `-O2`
- `-O3`
- `-Wall`
- `-Wextra`
- `-std=c++17`
- `-std=c++20`

Run flags are rejected for Stage 1.

## Limit Rules

Optional build and run limit overrides are accepted only inside these ranges:

- `wall_time_ms`: `1` to `30000`
- `memory_kb`: `1024` to `1048576`
- `max_processes`: `1` to `256`

## Plan Check Through Milestone 4

| Milestone | Plan Status | Notes |
|---|---|---|
| Milestone 1 | Done | Go module, executable entrypoint, package skeletons, config defaults, and Makefile targets exist. |
| Milestone 2 | Done | `net/http` server starts, `/healthz` returns JSON HTTP 200, and request logging writes to stdout. |
| Milestone 3 | Done | `/run` request and response models, JSON error shape, body size limit, and JSON decode validation exist. |
| Milestone 4 | Done | Filename, source size, test count, stdin/expected stdout size, C++ build flag, and limit override validation exist with unit tests. |

Later milestones are intentionally not implemented yet: language registry, workspace lifecycle, runner execution, nsjail, Docker, integration tests, and final docs.

## Verification

These checks passed:

```sh
make build
make test
make lint
```

Manual checks to run against `make run`:

```sh
curl -i -X POST http://localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"py3","source":"print(1)","source_filename":"../main.py","tests":[{"expected_stdout":"1\n"}]}'

curl -i -X POST http://localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"cpp","source":"int main(){}","build":{"flags":["-O2","-pipe"]},"tests":[{"expected_stdout":""}]}'
```

Both should return HTTP 400. A structurally valid request with allowed values should still return HTTP 501 until execution is implemented.
