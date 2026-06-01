# Milestone 6

Milestone 6 adds the workspace lifecycle for valid `/run` requests. The service now creates a unique temporary workspace, writes the submitted source file, and removes the workspace before returning. Command execution still starts in Milestone 7.

## What Was Added

- `internal/runner/workspace.go` defines:
  - `Workspace`
  - `NewWorkspace`
  - `Path`
  - `WriteSource`
  - `Cleanup`
- Workspaces are created under the configured jail root with the prefix `run-`.
- `/run` now prepares a workspace after validation and language defaults are applied.
- The submitted source is written to the request's effective `source_filename`.
- Workspace cleanup runs before `/run` returns.
- Workspace failures return HTTP 500 with error code `workspace_error`.
- Unit tests were added for:
  - unique workspace creation
  - source writing
  - filename-to-path safety
  - cleanup removing the workspace directory
  - `/run` cleanup behavior
  - `/run` workspace error behavior

## Workspace Rules

- A fresh directory is created for each valid `/run` request.
- The workspace root comes from config and defaults to `/tmp/goboxd`.
- The source file is written with `0600` permissions.
- Filenames are validated before paths are resolved.
- Path resolution keeps files inside the workspace directory.
- Cleanup uses filesystem APIs and removes the whole workspace directory.

## Current `/run` Behavior

Invalid requests still return HTTP 400 before any workspace is created.

Valid requests now:

1. Decode JSON.
2. Validate request fields.
3. Resolve the language from the registry.
4. Apply default filenames.
5. Create a workspace.
6. Write the submitted source file.
7. Clean up the workspace.
8. Return HTTP 501 because execution is not implemented yet.

## Plan Check Through Milestone 6

| Milestone | Plan Status | Notes |
|---|---|---|
| Milestone 1 | Done | Go module, executable entrypoint, package skeletons, config defaults, and Makefile targets exist. |
| Milestone 2 | Done | `net/http` server starts, `/healthz` returns JSON HTTP 200, and request logging writes to stdout. |
| Milestone 3 | Done | `/run` request and response models, JSON error shape, body size limit, and JSON decode validation exist. |
| Milestone 4 | Done | Filename, source size, test count, stdin/expected stdout size, flag, and limit validation exist with unit tests. |
| Milestone 5 | Done | Hardcoded `py3` and `cpp` definitions, registry lookup, default filenames, default limits, and unknown-language rejection exist. |
| Milestone 6 | Done | Unique workspaces are created under the jail root, source files are written safely, cleanup happens before return, and path safety is tested. |

Later milestones are intentionally not implemented yet: command execution, output capture, nsjail command construction, status mapping, Docker, integration tests, and final docs.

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
```

The valid request should return HTTP 501 until execution is implemented, and the configured jail root should not retain a `run-*` workspace after the response.
