# Milestone 7

Milestone 7 adds command execution behind a runner boundary. Valid `/run` requests now create a workspace, write the source file, build compiled languages, run each test, capture output, and return a JSON result. nsjail wrapping is still reserved for Milestone 8.

## What Was Added

- `internal/runner/runner.go` now defines:
  - `Runner`
  - `LocalRunner`
  - `Request`
  - `Step`
  - `Test`
  - `Result`
  - `BuildResult`
  - `TestResult`
  - `WorkspaceError`
- `internal/runner/command.go` now expands language command placeholders and executes commands with `os/exec`.
- `internal/runner/output.go` now caps captured stdout and stderr.
- `internal/runner/status.go` now contains the status strings and top-level result selection used by the runner.
- The HTTP server now owns a runner dependency.
- `/run` now validates and defaults the request, converts it into a runner request, calls the runner, and serializes the runner result.
- Workspace creation, source writing, command execution, and cleanup moved out of the HTTP handler.
- Build steps run for compiled languages before tests run.
- Build failures skip all tests with `not_executed`.
- Unit tests were added for:
  - interpreted command execution
  - compiled build-and-run execution
  - build failure skipping tests
  - captured output caps
  - default Python 3 execution
  - default C++ execution
  - API Python 3 execution
  - API C++ execution
  - API-to-runner delegation
  - workspace error propagation

## Runner Rules

- A fresh workspace is created for each runner request.
- The submitted source is written before any command starts.
- Commands run with the workspace as their working directory.
- `{source}` and `{artifact}` placeholders are expanded from the effective filenames.
- Build flags are appended to the build command after validation.
- Run flags are supported by the runner, but Stage 1 validation still rejects them.
- Wall-time limits are enforced with command contexts.
- Memory and process limits are carried through the request model for nsjail in Milestone 8.
- Captured stdout and stderr are capped using server config values.
- Truncated stdout is treated as non-matching output.
- Cleanup runs before the runner returns on success, user-code failure, or runner error.

## Current `/run` Behavior

Invalid requests still return HTTP 400 before execution starts.

Valid requests now:

1. Decode JSON.
2. Validate request fields.
3. Resolve the language from the registry.
4. Apply default filenames.
5. Convert API fields to a runner request.
6. Create a workspace.
7. Write the submitted source file.
8. Build the artifact when the language has a build command.
9. Run each test command with the submitted stdin.
10. Capture stdout, stderr, exit code, and duration.
11. Compare captured stdout with `expected_stdout`.
12. Clean up the workspace.
13. Return HTTP 200 with a run result.

User-code outcomes now return JSON results instead of HTTP 501. Workspace failures still return HTTP 500 with error code `workspace_error`, and command startup failures return HTTP 500 with error code `internal_error`.

## Result Statuses

The runner now emits the statuses needed for basic execution:

| Outcome | Status |
|---|---|
| Build succeeds or is not needed | `ok` build status |
| Build command exits non-zero | `failed` build status and top-level `build_failed` |
| Test exits zero and stdout matches exactly | `accepted` |
| Test exits zero and stdout differs | `wrong_output` |
| Test exceeds wall-time limit | `time_exceeded` |
| Test exits non-zero | `runtime_error` |
| Build failed before tests | `not_executed` per test |

Milestone 9 will broaden status mapping tests and refine the remaining specification details.

## Plan Check Through Milestone 7

| Milestone | Plan Status | Notes |
|---|---|---|
| Milestone 1 | Done | Go module, executable entrypoint, package skeletons, config defaults, and Makefile targets exist. |
| Milestone 2 | Done | `net/http` server starts, `/healthz` returns JSON HTTP 200, and request logging writes to stdout. |
| Milestone 3 | Done | `/run` request and response models, JSON error shape, body size limit, and JSON decode validation exist. |
| Milestone 4 | Done | Filename, source size, test count, stdin/expected stdout size, flag, and limit validation exist with unit tests. |
| Milestone 5 | Done | Hardcoded `py3` and `cpp` definitions, registry lookup, default filenames, default limits, and unknown-language rejection exist. |
| Milestone 6 | Done | Unique workspaces are created under the jail root, source files are written safely, cleanup happens before return, and path safety is tested. |
| Milestone 7 | Done | Command execution lives behind a runner interface, build and run commands execute locally, output is capped, and `/run` returns JSON results. |

Later milestones are intentionally not implemented yet: nsjail command construction, Docker, Docker Compose, broader status mapping tests, integration tests, and final docs.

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
  -d '{"language":"py3","source":"print(1)","tests":[{"expected_stdout":"1\n"}]}'

curl -i -X POST http://localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"cpp","source":"#include <iostream>\nint main(){ std::cout << 1 << std::endl; }","tests":[{"expected_stdout":"1\n"}]}'
```

Both valid requests should now return HTTP 200 with top-level status `accepted` when `python3` and `g++` are installed locally.
