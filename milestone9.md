# Milestone 9

Milestone 9 formalizes result status mapping. The runner now has dedicated helpers for build status, test status, and top-level status selection, with unit tests covering the Stage 1 status contract.

## What Was Added

- `internal/runner/status.go` now defines the full Stage 1 status vocabulary used by the runner:
  - build statuses
  - test statuses
  - top-level statuses
- Build command results are mapped by `buildStatusFromCommand`.
- Test command results are mapped by `testStatusFromCommand`.
- Top-level response status is selected by `topLevelStatus`.
- The runner now maps:
  - successful output to `accepted`
  - mismatched output to `wrong_output`
  - truncated stdout to `wrong_output`
  - build command failure to `build_failed`
  - non-zero runtime exit to `runtime_error`
  - command timeout to `time_exceeded`
  - internal result statuses to `internal_error`
- Unit tests were added for:
  - build status mapping
  - test status mapping
  - top-level accepted selection
  - build failure selection
  - wrong output selection
  - timeout selection
  - memory-exceeded status propagation
  - runtime error selection
  - internal error selection
  - first non-accepted test selection
  - unknown status fallback to `internal_error`

## Status Mapping Rules

Build command mapping:

| Command Outcome | Build Status |
|---|---|
| Exit code `0` | `ok` |
| Non-zero exit code | `failed` |
| Timed out | `failed` |

Test command mapping:

| Command Outcome | Test Status |
|---|---|
| Exit code `0` and stdout matches exactly | `accepted` |
| Exit code `0` and stdout differs | `wrong_output` |
| Captured stdout was truncated | `wrong_output` |
| Timed out | `time_exceeded` |
| Non-zero exit code | `runtime_error` |

Top-level mapping:

| Result Shape | Top-Level Status |
|---|---|
| Build `ok` and all tests `accepted` | `accepted` |
| Build `failed` | `build_failed` |
| First non-accepted test is `wrong_output` | `wrong_output` |
| First non-accepted test is `output_whitespace_mismatch` | `output_whitespace_mismatch` |
| First non-accepted test is `time_exceeded` | `time_exceeded` |
| First non-accepted test is `memory_exceeded` | `memory_exceeded` |
| First non-accepted test is `runtime_error` | `runtime_error` |
| Build or test result is `internal_error` | `internal_error` |
| Unknown or inconsistent status | `internal_error` |

## Current Error Boundary

User-code outcomes continue to return HTTP 200 with result statuses.

Server-side failures still follow the error contract from earlier milestones:

- workspace lifecycle failures return HTTP 500 with `workspace_error`
- nsjail startup/configuration failures return HTTP 500 with `sandbox_error`
- unexpected server failures return HTTP 500 with `internal_error`

The `internal_error` result status is now represented in the runner's status vocabulary and top-level selection logic, but workspace and sandbox startup failures are still API errors rather than successful run results.

## Plan Check Through Milestone 9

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
| Milestone 9 | Done | Status mapping helpers and unit tests now cover build, test, top-level, and internal fallback behavior. |

Later milestones are intentionally not implemented yet: Docker, Docker Compose, integration tests, and final docs.

## Verification

These checks passed:

```sh
make build
make test
make lint
```

Local environment note: `nsjail` is still not installed on this machine, so live sandboxed Python/C++ execution was not run locally. Status mapping is covered by unit tests that do not require nsjail.
