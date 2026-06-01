# goboxd Stage 1 Build Plan

This document is a from-scratch plan for building only Stage 1 of `goboxd` in Go. It does not include implementation code. The goal is to create a working prototype that satisfies the Stage 1 bar while keeping the project easy to extend later.

## 1. Stage 1 Goal

Stage 1 requires a Go HTTP service that:

- Builds and runs in Docker.
- Exposes `GET /healthz` and returns HTTP 200.
- Exposes `POST /run`.
- Runs at least two languages end-to-end:
  - One interpreted language: choose Python 3.
  - One compiled language: choose C++.
- Returns per-test results.
- Has unit tests.
- Has a readable README.
- Has a clean commit history.

Recommended Stage 1 language choices:

| Language | Type | Reason |
|---|---:|---|
| Python 3 | Interpreted | Simple run path, no build step, easy smoke tests. |
| C++ | Compiled | Directly exercises build + run behavior, compiler flags, artifacts, and build failures. |

Reason to choose Python 3 and C++: together they cover the two main execution shapes the project needs: source-only interpreted execution and compiled artifact execution.

## 2. What Stage 1 Should Not Try To Finish

Keep Stage 1 focused. Do not build the whole Stage 2 or Stage 3 system yet.

Out of scope for Stage 1:

- All seven languages.
- YAML language registration.
- `/readyz`.
- `/info`.
- Full flag allow-listing for every language.
- Load testing.
- Benchmark documentation.
- Bounded queue implementation.
- Advanced security hardening for all seven listed holes.

However, the design should leave room for these later. Stage 1 should avoid hardcoding behavior directly inside HTTP handlers.

## 3. Recommended Repository Structure

Use this structure:

```text
goboxd/
  cmd/
    goboxd/
      main.go
  internal/
    api/
      server.go
      handlers.go
      request.go
      response.go
      errors.go
    runner/
      runner.go
      workspace.go
      command.go
      output.go
      status.go
    language/
      registry.go
      language.go
    sandbox/
      nsjail.go
      limits.go
    config/
      config.go
    validate/
      filename.go
      flags.go
  docs/
    api.md
    architecture.md
  tests/
    requests/
      py3-hello.json
      cpp-hello.json
  Dockerfile
  docker-compose.yml
  Makefile
  go.mod
  go.sum
  README.md
```

Why this structure:

- `cmd/goboxd`: keeps the executable entrypoint small.
- `internal/api`: owns HTTP parsing, validation errors, and response shape.
- `internal/runner`: owns the build/run/test loop.
- `internal/language`: owns language definitions. In Stage 1 this can be a small in-memory registry; in Stage 2 it can load YAML without changing the HTTP layer.
- `internal/sandbox`: owns nsjail command construction and resource limits.
- `internal/config`: owns environment defaults like port, source size limit, and jail directory.
- `internal/validate`: keeps filename and flag checks testable.
- `docs`: holds details that would make the README too long.
- `tests/requests`: gives you reusable manual and integration test payloads.

## 4. High-Level Architecture

Request flow:

1. HTTP client sends `POST /run`.
2. API layer validates JSON shape and request size.
3. API layer checks language exists.
4. API layer validates filenames and flags.
5. Runner creates a unique temporary workspace.
6. Runner writes submitted source into the workspace.
7. If the language has a build step, runner builds the artifact inside nsjail.
8. For each test:
   - Run the program inside nsjail.
   - Feed the test `stdin`.
   - Capture stdout, stderr, duration, and exit result.
   - Compare stdout to `expected_stdout`.
9. Runner removes the workspace.
10. API returns a `200` response for user-code outcomes.

Important rule: user-code failures are not server failures. Compilation errors, wrong output, runtime errors, and timeouts should return HTTP 200 with the correct status.

Use HTTP 400 only when the request is invalid before execution starts.

Use HTTP 500 only when the server itself cannot perform the run, such as missing nsjail, failing to create a workspace, disk errors, or unexpected internal errors.

## 5. API Surface For Stage 1

### `GET /healthz`

Required behavior:

- Always cheap.
- Does not check compilers or nsjail.
- Returns HTTP 200 when the Go process is alive.
- Response body should be JSON with status `ok`.

Reason: liveness checks should not depend on external tools. More expensive checks belong in `/readyz`, which is Stage 2.

### `POST /run`

Required request fields:

| Field | Required | Stage 1 behavior |
|---|---:|---|
| `language` | Yes | Must be `py3` or `cpp`. Unknown language returns 400. |
| `source` | Yes | Must be UTF-8 text and below max source size. |
| `source_filename` | Optional | Use default from language when missing. Validate if supplied. |
| `artifact_filename` | Optional | Use default from language when missing. Validate if supplied. |
| `build` | Optional | For C++, allow limit overrides and safe flags. Python ignores build. |
| `run` | Optional | Allow limit overrides. |
| `tests` | Yes | Must contain at least one test. |

Each test should support:

| Field | Required | Behavior |
|---|---:|---|
| `stdin` | No | Default to empty string. |
| `expected_stdout` | Yes | Compare exactly against captured stdout. |

Stage 1 response fields:

| Field | Behavior |
|---|---|
| `status` | Top-level status derived from build and tests. |
| `build` | Present for all requests. Python can return build status `ok` with zero duration. |
| `tests` | One result per submitted test. |

Build result fields:

| Field | Behavior |
|---|---|
| `status` | `ok`, `failed`, or `internal_error`. |
| `stdout` | Captured build stdout, capped. |
| `stderr` | Captured build stderr, capped. |
| `duration_ms` | Build duration in milliseconds. |

Test result fields:

| Field | Behavior |
|---|---|
| `status` | One of the allowed test statuses. |
| `stdout` | Captured stdout, capped. |
| `stderr` | Captured stderr, capped. |
| `duration_ms` | Run duration in milliseconds. |
| `memory_peak_kb` | Use zero or omit only if you cannot measure yet; prefer returning zero consistently for Stage 1. |

## 6. Status Rules

Use the status vocabulary from the specification.

Build statuses:

| Status | Meaning |
|---|---|
| `ok` | Build succeeded or no build was needed. |
| `failed` | Compiler ran and returned a non-zero exit code. |
| `internal_error` | Server failed while trying to build. |

Test statuses:

| Status | Meaning |
|---|---|
| `accepted` | Program exited successfully and stdout matched exactly. |
| `wrong_output` | Program exited successfully but stdout did not match. |
| `output_whitespace_mismatch` | Optional in Stage 1. Use only if you implement whitespace-aware comparison. |
| `time_exceeded` | Program exceeded wall-time limit. |
| `memory_exceeded` | Program exceeded memory limit. |
| `runtime_error` | Program exited with a non-zero status or signal. |
| `not_executed` | Build failed, so the test was skipped. |
| `internal_error` | Server failed while trying to run the test. |

Top-level statuses:

| Status | Rule |
|---|---|
| `accepted` | Build is `ok` and every test is `accepted`. |
| `build_failed` | Build status is `failed`. |
| `wrong_output` | First non-accepted test has `wrong_output`. |
| `output_whitespace_mismatch` | First non-accepted test has `output_whitespace_mismatch`. |
| `time_exceeded` | First non-accepted test has `time_exceeded`. |
| `memory_exceeded` | First non-accepted test has `memory_exceeded`. |
| `runtime_error` | First non-accepted test has `runtime_error`. |
| `internal_error` | Build or test has `internal_error`. |

If the build fails:

- Top-level status must be `build_failed`.
- Every test status must be `not_executed`.
- Do not try to run the program.

## 7. Stage 1 Language Registry

Use a small registry abstraction even if languages are hardcoded in Stage 1.

Recommended language ids:

| ID | Name | Type |
|---|---|---|
| `py3` | Python 3 | Interpreted |
| `cpp` | C++ | Compiled |

Each language definition should contain:

| Field | Purpose |
|---|---|
| ID | API language name. |
| Display name | Human-readable name. |
| Default source filename | Used when request omits `source_filename`. |
| Default artifact filename | Used for compiled languages. |
| Build command definition | Only for compiled languages. |
| Run command definition | For all languages. |
| Default build limits | Used for build step. |
| Default run limits | Used for each test. |
| Build flag allow-list | For C++ only in Stage 1. |
| Run flag allow-list | Empty in Stage 1 unless needed. |

Reason: Stage 2 requires plug-and-play YAML languages. If Stage 1 already has a registry boundary, Stage 2 becomes replacing hardcoded definitions with config loading.

## 8. Resource Limits

Use defaults that are practical inside Docker.

Suggested Stage 1 defaults:

| Limit | Python 3 run | C++ build | C++ run |
|---|---:|---:|---:|
| Wall time | 3 seconds | 5 seconds | 3 seconds |
| Memory | 128 MiB | 1 GiB | 256 MiB |
| Max processes | 64 | 100 | 64 |

Also add server-level request limits:

| Limit | Suggested value | Reason |
|---|---:|---|
| Max source size | 256 KiB | Matches spec default. |
| Max tests | 50 | Prevents huge fan-out. |
| Max stdin per test | 64 KiB | Prevents large request memory use. |
| Max expected stdout per test | 64 KiB | Prevents large comparison memory use. |
| Max captured stdout | 64 KiB | Prevents unbounded output memory growth. |
| Max captured stderr | 64 KiB | Prevents unbounded output memory growth. |

Reason: even in Stage 1, request and output caps prevent the easiest denial-of-service cases and are simple to unit test.

## 9. Filename Validation

Validate `source_filename` and `artifact_filename` before creating files.

Rules:

- Must be a single path component.
- Must not contain `/`.
- Must not contain `\`.
- Must not be empty.
- Must not start with `.`.
- Must not be `.` or `..`.
- Must stay under a fixed length cap, such as 128 characters.
- Prefer a conservative character set: letters, digits, `_`, `-`, and `.`.

Reason: this closes path traversal in the most direct way and keeps file creation predictable.

## 10. Flag Validation

For Stage 1, only support C++ build flags.

Suggested allow-list:

| Pattern | Reason |
|---|---|
| `-O0` | Optimization level. |
| `-O1` | Optimization level. |
| `-O2` | Optimization level. |
| `-O3` | Optimization level. |
| `-Wall` | Warning flag. |
| `-Wextra` | Warning flag. |
| `-std=c++17` | Common standard. |
| `-std=c++20` | Modern standard. |

Reject everything else with HTTP 400.

Do not allow broad patterns in Stage 1 unless you test them carefully.

Reason: arbitrary compiler flags can cause compile-time code execution or access unexpected files.

## 11. Workspace Management

For each `POST /run`:

1. Create a new unique temporary directory under a configured jail root.
2. Write the source file inside that directory.
3. Run build and test commands from that directory.
4. Always remove the directory before returning.

Rules:

- Use filesystem APIs, not shell commands, to create and delete directories.
- Use a unique directory per request.
- Use `defer`-style cleanup at the request-runner boundary.
- Do not reuse workspaces.
- Do not place workspaces inside the project directory.

Suggested default:

| Setting | Value |
|---|---|
| Jail root | `/tmp/goboxd` inside container |
| Workspace prefix | `run-` |

Reason: unique temp directories prevent request interference and make cleanup reliable.

## 12. nsjail Plan

Stage 1 should use nsjail rather than plain host execution.

Why:

- The brief says untrusted code should run inside nsjail.
- Adding nsjail later can change command execution behavior.
- Using nsjail from the start catches Docker capability and mount issues early.

Docker requirements:

- Build or install nsjail inside the container.
- Install Python 3.
- Install C++ compiler tools.
- Run the Go service as the container entrypoint.
- Document any Docker run flags needed for nsjail.

Stage 1 nsjail behavior:

- Run each build and test command through nsjail.
- Set wall-time limit.
- Set memory limit where practical.
- Set process limit where practical.
- Set working directory to the temporary workspace.
- Mount only what is needed to compile and run.
- Capture stdout and stderr from the child process.

If full nsjail isolation takes longer than expected, build the runner interface so the execution backend can be swapped, but do not claim Stage 1 is complete until Docker execution through nsjail works.

## 13. Error Contract

Return HTTP 400 for request errors:

| Error code | When |
|---|---|
| `bad_json` | Request body is not valid JSON. |
| `unknown_language` | Language id is not registered. |
| `source_required` | Source is missing. |
| `source_too_large` | Source exceeds max size. |
| `tests_required` | Tests missing or empty. |
| `too_many_tests` | Tests exceed max test count. |
| `invalid_filename` | Source or artifact filename fails validation. |
| `disallowed_flag` | A build or run flag is not allowed. |
| `limit_out_of_range` | Requested limit override is invalid. |

Return HTTP 500 for server errors:

| Error code | When |
|---|---|
| `workspace_error` | Cannot create or clean workspace. |
| `sandbox_error` | Cannot start nsjail. |
| `internal_error` | Unexpected server failure. |

Reason: the judge will expect user-code failure to be represented in the JSON result, not as HTTP 500.

## 14. Implementation Milestones

### Milestone 1: Initialize the project

Tasks:

- Create `go.mod`.
- Create `cmd/goboxd`.
- Create the basic internal package directories.
- Add a simple config object with defaults.
- Add Makefile targets.

Expected result:

- `make build` produces the `goboxd` binary.
- No HTTP behavior yet.

### Milestone 2: Add HTTP server and health check

Tasks:

- Start a Go HTTP server.
- Add `GET /healthz`.
- Add JSON response helper.
- Add request logging at least to stdout.

Expected result:

- Running the service locally returns HTTP 200 for `/healthz`.

### Milestone 3: Define request and response models

Tasks:

- Add request structs.
- Add response structs.
- Add error response shape.
- Add body size limit.
- Add JSON decode validation.

Expected result:

- Bad JSON returns HTTP 400.
- Empty or malformed requests return clear HTTP 400 errors.

### Milestone 4: Add validation

Tasks:

- Add filename validator.
- Add source size validation.
- Add tests count validation.
- Add stdin and expected stdout size validation.
- Add C++ build flag validation.
- Add limit override validation.

Expected result:

- Invalid requests are rejected before any file is created.
- Unit tests cover validators.

### Milestone 5: Add language registry

Tasks:

- Add hardcoded `py3` definition.
- Add hardcoded `cpp` definition.
- Add lookup by language id.
- Add default filenames and limits.

Expected result:

- Unknown language returns HTTP 400.
- `py3` and `cpp` are recognized.

### Milestone 6: Add workspace lifecycle

Tasks:

- Create unique temp workspace per request.
- Write submitted source file.
- Ensure cleanup happens on every return path.
- Add tests for filename-to-path behavior.

Expected result:

- Each request gets a clean directory.
- No path traversal is possible through filenames.

### Milestone 7: Add command execution without language logic in handlers

Tasks:

- Add a runner interface.
- Add build execution for compiled languages.
- Add run execution for each test.
- Capture stdout, stderr, exit code, and duration.
- Cap captured output.

Expected result:

- The runner can execute a simple Python program and a simple C++ program.
- HTTP handler only coordinates validation and calls the runner.

### Milestone 8: Add nsjail execution

Tasks:

- Build nsjail command construction in `internal/sandbox`.
- Route build and run commands through nsjail.
- Apply wall-time, memory, and process limits.
- Confirm paths work inside Docker.

Expected result:

- Python and C++ examples run inside nsjail from the container.

### Milestone 9: Add status mapping

Tasks:

- Map successful output to `accepted`.
- Map mismatched output to `wrong_output`.
- Map build compiler failure to `build_failed`.
- Map non-zero runtime exit to `runtime_error`.
- Map timeout to `time_exceeded`.
- Map internal runner errors to `internal_error`.

Expected result:

- Response status follows the specification.
- Unit tests cover top-level status selection.

### Milestone 10: Add Docker support

Tasks:

- Add Dockerfile.
- Install Go build dependencies.
- Install Python 3.
- Install C++ compiler.
- Add nsjail build/install step.
- Copy the compiled Go binary into the final image.
- Expose the service port.

Expected result:

- `docker build` succeeds.
- `docker run` starts the service.
- `/healthz` returns HTTP 200 from the container.
- `/run` works for Python 3 and C++ from the container.

### Milestone 11: Add Docker Compose

Tasks:

- Add `docker-compose.yml`.
- Map service port to the host.
- Set environment variables for port and jail root if needed.

Expected result:

- `docker compose up --build` starts the service.

### Milestone 12: Add tests

Unit tests:

- Config defaults.
- Filename validation.
- Flag allow-listing.
- Request validation.
- Status mapping.
- Output truncation.
- Workspace path safety.

Integration tests:

- `/healthz` returns 200.
- Python accepted case.
- Python wrong output case.
- C++ accepted case.
- C++ build failure case.

Reason: unit tests should cover logic that does not require nsjail. Integration tests can run in Docker where nsjail and language tools exist.

### Milestone 13: Add documentation

README should stay short:

- What `goboxd` is.
- Stage 1 scope.
- How to build.
- How to run.
- How to test.
- Link to docs.
- HTTP framework choice and reason in two sentences.

`docs/api.md` should include:

- `/healthz`.
- `/run`.
- Request fields.
- Response fields.
- Error behavior.
- Supported Stage 1 languages.

`docs/architecture.md` should include:

- Request flow.
- Package responsibilities.
- Sandbox flow.
- Stage 2 extension notes.

Reason: the spec asks for a readable README, and longer details belong in docs.

### Milestone 14: Final Stage 1 verification

Before calling Stage 1 complete, verify:

- `make build` passes.
- `make test` passes.
- `docker build` passes.
- `docker compose up --build` starts the service.
- `GET /healthz` returns 200.
- `POST /run` works for Python 3 accepted case.
- `POST /run` works for C++ accepted case.
- C++ compile error returns HTTP 200 with top-level `build_failed`.
- Unknown language returns HTTP 400.
- Invalid filename returns HTTP 400.
- Disallowed C++ flag returns HTTP 400.
- Oversized source returns HTTP 400.

## 15. Makefile Targets

Add these targets:

| Target | Purpose |
|---|---|
| `make build` | Build the Go binary. |
| `make run` | Run the service locally. |
| `make test` | Run unit tests. |
| `make integration` | Run Docker-based integration tests. |
| `make docker-build` | Build the Docker image. |
| `make docker-run` | Run the Docker image. |
| `make lint` | Run `go vet` and any configured linter. |
| `make clean` | Remove local build artifacts. |

Reason: the spec says common operations should be Makefile targets and the README should not rely on bare `go run` instructions.

## 16. Suggested Commit Plan

Keep the history reviewable:

1. Initialize Go module and project skeleton.
2. Add HTTP server and health check.
3. Add request/response models and validation.
4. Add language registry for Python 3 and C++.
5. Add workspace lifecycle and output capture.
6. Add nsjail-backed runner.
7. Add status mapping and tests.
8. Add Dockerfile and Compose.
9. Add docs and sample requests.
10. Final cleanup and verification.

Reason: small commits make it easier to review how the project grew and easier to debug regressions.

## 17. Stage 1 Acceptance Checklist

Use this checklist before submitting Stage 1:

- [ ] Go service starts.
- [ ] Docker image builds.
- [ ] Docker container starts.
- [ ] `/healthz` returns HTTP 200.
- [ ] `/run` supports Python 3.
- [ ] `/run` supports C++.
- [ ] Python accepted result works.
- [ ] Python wrong output result works.
- [ ] C++ accepted result works.
- [ ] C++ build failure result works.
- [ ] Unknown language returns HTTP 400.
- [ ] Invalid filename returns HTTP 400.
- [ ] Disallowed compiler flag returns HTTP 400.
- [ ] Source size limit exists.
- [ ] Test count limit exists.
- [ ] Captured output limit exists.
- [ ] Workspace cleanup happens on success and failure.
- [ ] Unit tests pass.
- [ ] Integration tests pass in Docker.
- [ ] README explains how to build, run, and test.
- [ ] Docs explain API and architecture.

## 18. Practical Build Order From Scratch

Follow this order if starting with an empty folder:

1. Create the repository skeleton.
2. Initialize the Go module.
3. Add the Makefile early, even if some targets are placeholders.
4. Implement `/healthz`.
5. Add request parsing for `/run`.
6. Add validation before adding execution.
7. Add Python 3 execution.
8. Add C++ build execution.
9. Add C++ run execution.
10. Add nsjail around execution.
11. Add status mapping.
12. Add Dockerfile.
13. Add Docker Compose.
14. Add unit tests.
15. Add Docker integration tests.
16. Write README and docs.
17. Run final verification from a clean Docker build.

This order keeps the service runnable throughout development and avoids mixing HTTP, validation, Docker, and sandboxing into one large change.

## 19. Main Design Decisions

| Decision | Recommendation | Reason |
|---|---|---|
| HTTP framework | Use `net/http` for Stage 1. | The API is small, and avoiding framework dependencies keeps the prototype easy to audit. |
| Language model | Use a registry abstraction with hardcoded Stage 1 entries. | Makes Stage 2 YAML loading easier without overbuilding Stage 1. |
| Sandbox backend | Use nsjail from the start. | The project is judged as a sandbox daemon, and Docker/nsjail issues should be solved early. |
| Workspace handling | Use unique temp directories and filesystem APIs. | Prevents path traversal and request collisions. |
| Output handling | Capture with fixed byte caps. | Prevents runaway programs from exhausting server memory. |
| Error handling | Separate request errors, user-code outcomes, and server failures. | Matches the API contract and avoids incorrect 5xx responses. |
| Tests | Unit test pure logic; integration test real execution. | Keeps local feedback fast while still proving Docker behavior. |

## 20. Definition Of Done For Stage 1

Stage 1 is done when a reviewer can clone the repo, run the Docker workflow, hit `/healthz`, and submit Python 3 and C++ programs to `/run` with correct per-test results.

The most important proof is not the amount of code. The proof is that the service runs inside Docker, handles invalid requests cleanly, executes both language types end-to-end, and returns statuses according to the contract.
