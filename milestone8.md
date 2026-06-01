# Milestone 8

Milestone 8 adds the nsjail execution path. The default `/run` runner now wraps build and test commands with nsjail, applies the request's effective limits to the sandbox command, and reports sandbox startup failures with the `sandbox_error` API code.

## What Was Added

- `internal/sandbox/nsjail.go` now defines:
  - `Command`
  - `NSJailConfig`
  - `BuildNSJailCommand`
  - `DefaultBinary`
- `internal/sandbox/limits.go` now defines:
  - `Limits`
  - `WallTimeSeconds`
  - `MemoryMiB`
- `internal/runner` now has a command executor boundary:
  - direct executor for unit tests and local debugging
  - nsjail executor for the default server path
- `runner.NewSandboxedRunner` is now the runner used by `api.NewServer`.
- `runner.NewSandboxedRunnerWithBinary` supports deterministic tests for sandbox startup errors.
- `runner.SandboxError` marks failures while starting or configuring nsjail.
- `/run` now maps sandbox backend failures to HTTP 500 with error code `sandbox_error`.
- Unit tests were added for:
  - nsjail command construction
  - nsjail limit unit conversion
  - nsjail command validation
  - API sandbox error mapping

## nsjail Command Shape

The sandbox package builds commands in this shape:

```text
nsjail --mode o --really_quiet \
  --chroot / \
  --cwd <workspace> \
  --disable_proc \
  --keep_env \
  --env TMPDIR=<workspace> \
  --bindmount <workspace>:<workspace> \
  --time_limit <seconds> \
  --rlimit_as <memory_mib> \
  --rlimit_nproc <max_processes> \
  -- <program> <args...>
```

The workspace is bind-mounted back to the same absolute path, so the existing language command definitions can keep using the effective filenames from the request:

- Python 3: `python3 main.py`
- C++ build: `g++ main.cpp -o main`
- C++ run: `./main`

## Limit Mapping

| Request Limit | nsjail Flag | Conversion |
|---|---|---|
| `wall_time_ms` | `--time_limit` | milliseconds rounded up to seconds |
| `memory_kb` | `--rlimit_as` | KiB rounded up to MiB |
| `max_processes` | `--rlimit_nproc` | passed through |

The Go runner still uses command contexts for wall-time enforcement, so local timeout handling remains active around the nsjail process.

## Current `/run` Behavior

Invalid requests still return HTTP 400 before execution starts.

Valid requests now:

1. Decode JSON.
2. Validate request fields.
3. Resolve the language from the registry.
4. Apply default filenames and limits.
5. Convert API fields to a runner request.
6. Create a workspace.
7. Write the submitted source file.
8. Wrap the build command in nsjail when a build step exists.
9. Wrap each test command in nsjail.
10. Capture stdout, stderr, exit code, and duration from the nsjail process.
11. Compare captured stdout with `expected_stdout`.
12. Clean up the workspace.
13. Return HTTP 200 for user-code outcomes.

If nsjail cannot be started or configured, `/run` returns HTTP 500 with:

```json
{"error":{"code":"sandbox_error","message":"sandbox error"}}
```

## Plan Check Through Milestone 8

| Milestone | Plan Status | Notes |
|---|---|---|
| Milestone 1 | Done | Go module, executable entrypoint, package skeletons, config defaults, and Makefile targets exist. |
| Milestone 2 | Done | `net/http` server starts, `/healthz` returns JSON HTTP 200, and request logging writes to stdout. |
| Milestone 3 | Done | `/run` request and response models, JSON error shape, body size limit, and JSON decode validation exist. |
| Milestone 4 | Done | Filename, source size, test count, stdin/expected stdout size, flag, and limit validation exist with unit tests. |
| Milestone 5 | Done | Hardcoded `py3` and `cpp` definitions, registry lookup, default filenames, default limits, and unknown-language rejection exist. |
| Milestone 6 | Done | Unique workspaces are created under the jail root, source files are written safely, cleanup happens before return, and path safety is tested. |
| Milestone 7 | Done | Command execution lives behind a runner interface, build and run commands execute locally, output is capped, and `/run` returns JSON results. |
| Milestone 8 | Done | nsjail command construction exists, the default runner routes build and run commands through nsjail, limits are translated, and sandbox startup errors are mapped. |

Later milestones are intentionally not implemented yet: Docker, Docker Compose, broader status mapping tests, integration tests, and final docs.

## Verification

These checks passed:

```sh
make build
make test
make lint
```

Local environment note: `nsjail` is not installed on this machine, so live sandboxed Python/C++ execution was not run locally. The new unit tests verify command construction and API error mapping. The full live check should run in the Docker/nsjail environment added in the Docker milestones.

Manual checks to run where `nsjail`, `python3`, and `g++` are installed:

```sh
curl -i -X POST http://localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"py3","source":"print(1)","tests":[{"expected_stdout":"1\n"}]}'

curl -i -X POST http://localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"cpp","source":"#include <iostream>\nint main(){ std::cout << 1 << std::endl; }","tests":[{"expected_stdout":"1\n"}]}'
```

Both valid requests should return HTTP 200 with top-level status `accepted` in an environment where nsjail can create its sandbox.
