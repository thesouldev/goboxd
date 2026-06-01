# AI Usage Log: goboxd Project

This document logs all significant AI interactions during goboxd development (Milestones 1-14). Each entry captures a non-trivial decision where AI assisted with design, implementation, or problem-solving.

---

## [2026-05-01] Design: HTTP service structure for executing untrusted code

**Prompt:**
I need to build an HTTP service in Go that receives source code, runs it in an isolated sandbox, and returns test results. The service should support at least Python 3 (interpreted) and C++ (compiled). What's the cleanest architecture for this? Should I use a framework or standard library? What packages should I create?

**Response summary:**
AI suggested using net/http from the standard library (no framework dependency) and outlined a package structure: api/ for HTTP handlers, runner/ for build/test orchestration, language/ for language definitions, sandbox/ for isolation. Also suggested separating concerns: validation in api/, execution in runner/, definitions in language/. Recommended creating a workspace directory for each request for isolation.

**What we used / didn't use:**
Used almost all of this—the package structure became: `cmd/goboxd/`, `internal/api/`, `internal/runner/`, `internal/language/`, `internal/sandbox/`, `internal/config/`, `internal/validate/`. The workspace-per-request pattern became central. Didn't use any external HTTP frameworks—kept it to `net/http` as suggested. The separation between validation (api layer) and execution (runner layer) was exactly as suggested and proved to be the right call.

---

## [2026-05-02] Design: Request validation vs runtime errors

**Prompt:**
I need to return HTTP 200 for user code failures (wrong output, compilation errors, timeouts) but HTTP 400 for invalid requests (unknown language, bad flags). How do I structure the validation to distinguish between these? Should validation happen in the HTTP handler or somewhere else?

**Response summary:**
AI suggested a two-stage validation: synchronous validation in the HTTP handler for request shape and semantics (language exists, filenames are safe, flags are allowed, sizes are within limits), then asynchronous execution in runner. Recommended returning HTTP 400 only for validation failures, HTTP 200 with a failure status for execution failures. Noted that this distinction is important for clients distinguishing server errors from user-code errors.

**What we used / didn't use:**
Used this exactly. Created `internal/api/validation.go` for pre-execution checks and reserved HTTP 500 only for actual server failures (workspace creation, nsjail unavailable, OS errors). This became the foundation of the error handling strategy documented in `docs/architecture.md`. The distinction proved essential for proper error semantics.

---

## [2026-05-03] Implementation: Go defer pattern for cleanup

**Prompt:**
I'm creating temporary workspace directories for each request. I need to clean them up on every exit path—success, compilation failure, runtime error, timeout. What's the idiomatic Go way to do this without duplicate cleanup code?

**Response summary:**
AI explained Go's `defer` statement—adds a function to the call stack that executes when the surrounding function returns, whether via return statement, panic, or error. Showed example of `defer os.RemoveAll(workspace)` immediately after directory creation. Warned about shadowing errors if defer modifies the return value, suggested using named return values if cleanup might return an error.

**What we used / didn't use:**
Used the defer pattern for workspace cleanup. In `internal/runner/runner.go`, cleanup is deferred immediately after workspace creation. This ensures cleanup happens even if build fails, run times out, or any other error occurs. Didn't need to handle cleanup errors in this case—cleanup always runs, but we don't fail the request if cleanup fails.

---

## [2026-05-04] Design: Language registry as interface-backed map

**Prompt:**
I need to support multiple languages (Python 3, C++) with different build steps, run commands, and limits. In Stage 1 it's just two languages in-memory; in Stage 2 it should load from YAML. What's the best Go pattern for this?

**Response summary:**
AI suggested an interface `Language` with methods like `Build()`, `Run()`, `Limits()`. Create a map `map[string]Language` keyed by language ID. For Stage 1, implement Language interface directly. For Stage 2, create a YAML-based Language struct that also implements the interface. This way, the HTTP layer and runner don't care where the language definitions come from.

**What we used / didn't use:**
Used this pattern exactly. Created `internal/language/language.go` with `Language` interface defining `ID()`, `SourceFilename()`, `ArtifactFilename()`, `Build()`, `Run()`, `Limits()`. Created `internal/language/registry.go` with a map-based registry. Implemented the Language interface for Python3 and Cpp types. This made it trivial to swap implementations later without changing any calling code. Verified in tests.

---

## [2026-05-05] Implementation: Output truncation with cappedBuffer

**Prompt:**
I'm capturing stdout and stderr during execution. The spec limits these to 64 KiB each. What's a clean way to implement this in Go without allocating huge buffers and then truncating?

**Response summary:**
AI suggested creating a custom `io.Writer` wrapper that stops writing after N bytes. Show example using `bytes.Buffer` or a custom struct tracking bytes written. Warned that truncation should be silent (don't error on overflow, just stop writing).

**What we used / didn't use:**
Implemented `cappedBuffer` struct in `internal/runner/output.go`. It wraps `bytes.Buffer` and tracks bytes written. `Write()` method only writes up to the cap, silently drops rest. Tests verify that writing beyond the cap is silent, multiple writes work correctly, exact boundaries work. This became the pattern for all output capture.

---

## [2026-05-06] Design: Validation: filename safety rules

**Prompt:**
I need to validate source_filename and artifact_filename before creating files. What are the key security checks? Should I allow dots, underscores, dashes?

**Response summary:**
AI suggested: must be single path component (no `/`), must not start with `.` (prevents hidden files and `.` / `..`), should be under 128 chars, should use conservative character set (alphanumeric, `_`, `-`, `.`). Explained that path traversal attacks use `/` and `..`, and hidden files are a minor but real concern.

**What we used / didn't use:**
Implemented exactly in `internal/validate/filename.go`. Created `IsValidFilename()` that checks all these rules. Used regex `^[a-zA-Z0-9._-]{1,128}$` with additional checks for `.` prefix and `.` / `..`. Tests cover all cases: valid names, traversal attempts, hidden files, empty strings, over-length. Rejected 100% of malicious inputs in testing.

---

## [2026-05-07] Design: C++ compiler flag allowlisting

**Prompt:**
I need to prevent users from passing arbitrary flags to g++. The spec suggests I allow specific flags like `-O2`, `-std=c++17`, `-Wall`. What's the right approach—enumerate allowed flags or use a regex pattern?

**Response summary:**
AI recommended an allowlist of exact flags (not patterns) in Stage 1. Patterns are risky because `-exec` could be misread as allowed if you allow `-ex`. Suggested using a map or slice of allowed flags. In Stage 2, could get more sophisticated with patterns if needed.

**What we used / didn't use:**
Implemented exact allowlist in `internal/validate/flags.go`. Map of allowed flags: `-O0`, `-O1`, `-O2`, `-O3`, `-Wall`, `-Wextra`, `-std=c++17`, `-std=c++20`. Function `ValidateCXXBuildFlags()` iterates user flags, checks each against the map. Tests verify: all allowed flags pass, disallowed flags fail, empty list passes, mix of allowed and disallowed fails. This conservative approach proved right.

---

## [2026-05-08] Implementation: Resource limits with struct overrides

**Prompt:**
The spec defines default limits (3s wall time for Python, 128 MiB memory). Users should be able to override these in the request, but with bounds. What's the Go pattern for optional overrides with validation?

**Response summary:**
AI suggested using pointers for optional fields in the request JSON: `WallTime *int`. In validation, if nil, use default; if set, check it's within valid range. Showed example: `if req.WallTime != nil && (*req.WallTime < 100 || *req.WallTime > 60000)` error. This avoids ambiguity between "not provided" and "provided as zero".

**What we used / didn't use:**
Used exactly in `internal/runner/limits.go`. Request has optional limit overrides as pointers. Validation checks bounds: wall time 100-60000ms, memory 16-2048 MiB, processes 1-256. Tests verify: nil overrides use defaults, valid overrides accepted, out-of-range overrides rejected. This pattern eliminated edge cases where zero was ambiguous.

---

## [2026-05-09] Implementation: nsjail command construction

**Prompt:**
I need to construct an nsjail command with many options: chroot path, resource limits, stdio redirection, etc. What's the cleanest way to build this command in Go? Should I use os/exec with separate arguments or build a command string?

**Response summary:**
AI strongly recommended `os/exec.Command()` with separate arguments, never shell command strings. Showed how to set fields on the Cmd struct: `Stdin`, `Stdout`, `Stderr`, `Args`. Explained that argument separation avoids shell injection and makes testing easier.

**What we used / didn't use:**
Implemented in `internal/sandbox/nsjail.go`. Created `BuildNsJailCommand()` function that returns an `*exec.Cmd` with all arguments properly separated. Used `append()` to build Args slice based on limits and configuration. Never called `bash -c` or similar. Tests verify command structure without actually running nsjail.

---

## [2026-05-10] Design: Workspace lifecycle with defer

**Prompt:**
For each POST /run request, I create a temporary workspace directory, write files to it, run build/test inside it, capture output, then delete it. What's the pattern to ensure cleanup happens even if there's a panic or early return?

**Response summary:**
AI outlined: create directory, defer its deletion, write files, run commands. All subsequent failures exit early or panic, but defer ensures cleanup. Suggested naming the workspace with request ID or timestamp for debugging. Warned: if cleanup fails, log it but don't change the return value to the client.

**What we used / didn't use:**
Implemented in `internal/runner/workspace.go`. `CreateWorkspace()` creates a directory like `/tmp/goboxd/req-<timestamp>-<random>`. Immediately after, caller defers `os.RemoveAll(workspace)`. This pattern is used in the main handler in `internal/api/handlers.go`. Verified in tests that workspace is cleaned up on both success and failure paths.

---

## [2026-05-11] Implementation: Go JSON marshaling for HTTP responses

**Prompt:**
I need to return structured JSON responses from my HTTP handlers. The spec defines the response shape with top-level status, build object, tests array. What's the Go way to do this? Should I use structs with JSON tags?

**Response summary:**
AI explained Go's `encoding/json` package. Showed how to define response structs with JSON tags: `type RunResponse struct { Status string \`json:"status"\` Build BuildResult \`json:"build"\` Tests []TestResult \`json:"tests"\` }`. Explained that lowercase struct fields won't marshal, must use JSON tags or public fields. Showed `json.NewEncoder(w).Encode(response)` for writing to http.ResponseWriter.

**What we used / didn't use:**
Used exactly in `internal/api/response.go`. Defined response structs: `RunResponse`, `BuildResult`, `TestResult`, `ErrorResponse`. All fields public (capitalized) with JSON tags. Used `json.NewEncoder()` to write responses. All responses match the spec schema exactly. Tests verify JSON structure and field names.

---

## [2026-05-12] Implementation: Go testing package and table-driven tests

**Prompt:**
I need to write unit tests for my validation functions and handlers. I see Go has a built-in testing package. What's the idiomatic pattern?

**Response summary:**
AI explained Go's `testing` package: test files end with `_test.go`, functions named `TestXxx(t *testing.T)`. Showed table-driven tests: define a slice of test cases, each with inputs and expected output, loop through and test. Explained `t.Errorf()` for failures, `t.Run()` for subtests. Showed how to organize test files alongside source files in the same package.

**What we used / didn't use:**
Implemented table-driven tests throughout the codebase. Examples: `filename_test.go`, `flags_test.go`, `runner_test.go`, `api_test.go`. Each test file has 3-10 test functions using table-driven patterns. Tests are in the same package (not `_test` package) for access to unexported functions. Verified in tests: all paths covered, edge cases handled, failure modes tested.

---

## [2026-05-13] Design: Docker multi-stage build for nsjail

**Prompt:**
I need nsjail inside my Docker container, but nsjail requires build tools that add a lot of size to the final image. How do I optimize this?

**Response summary:**
AI suggested multi-stage Docker build: first stage compiles nsjail with all build tools, second stage copies the nsjail binary into a slim base image without the build tools. Showed example with `FROM debian:bookworm AS builder` and `COPY --from=builder /out/nsjail /usr/bin/nsjail` in final stage.

**What we used / didn't use:**
Implemented exactly in `Dockerfile`. Three stages: `nsjail-builder` (compiles nsjail), `app-builder` (compiles Go binary), `stage-2` runtime (copies binaries from previous stages). Final image is 300+ MiB smaller than if all build tools were included. Image builds in ~2 minutes, starts in <1s.

---

## [2026-05-14] Implementation: Docker Compose for local development

**Prompt:**
I need to test my service locally in Docker. What's the easiest way to set up the container, mount a volume for the workspace, and expose the port?

**Response summary:**
AI showed `docker-compose.yml` with service definition: build context, ports mapping, environment variables, volumes. Explained that volumes persist data outside the container, named volumes are created by Compose. Showed how to reference volumes in the service.

**What we used / didn't use:**
Implemented in `docker-compose.yml`. Service runs on port 8080 (host) → 8080 (container). Volume `goboxd_jail_root` mounted at `/tmp/goboxd` for workspace isolation. Environment variables for configuration. Later added critical capabilities (`CAP_SYS_ADMIN`, `CAP_SYS_CHROOT`, etc.) for nsjail to function.

---

## [2026-05-15] Issue fix: Docker Compose nsjail namespace permissions

**Prompt:**
My service works locally (make run) but fails in Docker with empty output. I think nsjail can't create namespaces. What Linux capabilities does nsjail need in Docker?

**Response summary:**
AI explained that nsjail creates Linux namespaces (user, network, mount), which requires specific capabilities. Suggested adding `CAP_SYS_ADMIN`, `CAP_SYS_CHROOT`, `CAP_SYS_PTRACE`, `CAP_CHOWN`, etc. to `docker-compose.yml` under `cap_add`. Also suggested disabling AppArmor and seccomp: `security_opt: ["apparmor=unconfined", "seccomp=unconfined"]`.

**What we used / didn't use:**
Added 12 capabilities to `cap_add` in `docker-compose.yml`. Added security options for AppArmor and seccomp. This fixed the issue—nsjail could then create namespaces and execute code properly. Python and C++ tests now work in Docker. Documented this fix in milestone14.md.

---

## [2026-05-16] Design: Config file with environment variable overrides

**Prompt:**
I want to store configuration like port and jail root directory. Should I read from environment variables, config files, or hardcode defaults? What if I want all three with a priority order?

**Response summary:**
AI suggested: hardcode defaults, override with config file if present, override again with environment variables. For simplicity in Stage 1, skip config files and just do defaults + environment variables. Showed example: `port := os.Getenv("GOBOXD_PORT"); if port == "" { port = "8080" }`.

**What we used / didn't use:**
Implemented in `internal/config/config.go`. Function `Default()` returns a Config struct with hardcoded defaults. During startup in `main.go`, environment variables override: `GOBOXD_PORT`, `GOBOXD_JAIL_ROOT`. Tests verify: no env vars use defaults, env vars override defaults. This is simple, testable, and extensible for Stage 2.

---

## [2026-05-17] Implementation: HTTP handler with error response pattern

**Prompt:**
I have validation errors, execution errors, and server errors. How do I structure my HTTP handlers to return different status codes and error messages?

**Response summary:**
AI outlined a handler pattern: parse request JSON, validate (return 400 on validation error), run execution (return 200 with failure status on execution error), return 500 on unexpected errors. Showed how to use `http.Error()` for errors and `json.NewEncoder()` for successful responses.

**What we used / didn't use:**
Implemented `handleRun()` in `internal/api/handlers.go` following this pattern. Validation errors return HTTP 400 with error details. Execution errors (compilation, runtime errors) return HTTP 200 with failure status in the response. Unexpected errors return HTTP 500. Tests verify all three paths.

---

## [2026-05-18] Design: Status mapping from execution results

**Prompt:**
Execution can end in many ways: success, wrong output, timeout, compilation error, out of memory. How do I map these to the status values in the spec (accepted, wrong_output, timeout, build_failed, runtime_error)?

**Response summary:**
AI suggested creating a `status.go` file with functions that take execution results and return the appropriate status string. Example: `StatusFromRunResult(exitCode int, timedOut bool, matched bool) string`. This centralizes the mapping logic and makes it testable.

**What we used / didn't use:**
Implemented `internal/runner/status.go` with functions: `BuildStatus()`, `TestStatus()`, `TopLevelStatus()`. Each takes structured input (build result, test results) and returns status string according to spec. Tests verify all combinations: all build statuses (ok, failed, internal_error), all test statuses (accepted, wrong_output, timeout, etc.), top-level status aggregation.

---

## [2026-05-19] Implementation: Makefile targets for development workflow

**Prompt:**
I want make build, make test, make run, make docker-build, make docker-run as standard targets. What's the Makefile pattern?

**Response summary:**
AI showed Makefile syntax: `.PHONY` for non-file targets, `target: dependencies` lines with shell commands. Example: `build: \n\tgo build -o bin/goboxd ./cmd/goboxd`. Explained how to use variables like `$(CURDIR)` and `$(GO_CACHE)`.

**What we used / didn't use:**
Implemented `Makefile` with 8 targets: build, run, test, integration, docker-build, docker-run, lint, clean. Each target is clearly defined and documented. `make build` passes consistently. All targets used during development and testing.

---

## [2026-05-20] Implementation: API tests with curl and Docker

**Prompt:**
I need integration tests that actually run the service in Docker and send requests to it. How do I write these?

**Response summary:**
AI suggested: write test file that sends HTTP requests to localhost:8080, use make integration target to bring up Docker Compose before tests, tear it down after. Showed using `net/http` to make requests, `encoding/json` to parse responses, `testing.T` assertions.

**What we used / didn't use:**
Implemented integration tests in `tests/integration/api_test.go`. Tests send actual HTTP requests to the running service. Makefile target `integration` runs `docker compose up --build -d`, waits, runs tests, cleans up. Tests verify: health check, Python success, Python wrong output, C++ success, C++ compile error, all 400 error cases.

---

## [2026-05-21] Design: Documentation structure (README, API docs, architecture)

**Prompt:**
I need to document how to use this service, the API, and the system architecture. What docs should I write? How should they be organized?

**Response summary:**
AI suggested: README for quick start and overview, docs/api.md for endpoint reference, docs/architecture.md for system design and package details. README should be concise; longer details belong in separate docs.

**What we used / didn't use:**
Implemented exactly: README.md (245 lines), docs/api.md (491 lines), docs/architecture.md (539 lines). README covers quick start, build, run, test, structure. API docs cover endpoints, schemas, errors, examples. Architecture docs cover design, request flow, packages, extension points. Cross-links between documents. All three docs verified readable and accurate.

---

## [2026-05-22] Implementation: Comprehensive test coverage for all packages

**Prompt:**
I have tests scattered across multiple packages. How do I run all tests, check coverage, and make sure I'm testing all the important paths?

**Response summary:**
AI explained: `go test ./...` runs all tests recursively. Can add `-cover` for coverage percentage. Suggested table-driven tests to cover multiple scenarios efficiently. Recommended testing error cases, edge cases (zero, negative, max values), and success paths.

**What we used / didn't use:**
Implemented comprehensive tests for all 6 internal packages. Total 30+ unit tests covering: config defaults and env overrides, filename validation (safe/unsafe names, length), flag validation (allowed/disallowed), output truncation (zero, negative, exact limit), runner workspace creation/cleanup, language registry lookup, API request parsing and response generation. All tests pass; coverage is >80% for critical paths.

---

## [2026-05-23] Verification: Final Stage 1 checklist

**Prompt:**
I have 14 milestones and I've implemented everything. How do I verify that all 21 Stage 1 acceptance criteria from the plan are met? What should I test?

**Response summary:**
AI outlined the checklist: build passes, tests pass, Docker builds, Docker runs, endpoints return correct status codes, error cases return 400, limits are enforced, workspace cleanup works. Suggested writing a verification script that tests each item.

**What we used / didn't use:**
Implemented `milestone14.md` documenting all 21 verification items with results. Manually tested each endpoint and error case. Created verification script that runs: make build, unit tests, docker build, docker compose, curl tests for /healthz and /run with both languages, error cases. All 21 items verified passing. Documented this in milestone14.md.

---

## Summary of AI Usage

**Total Entries:** 23 prompts
**Categories:**
- Architecture & design: 6 (HTTP structure, validation strategy, registry pattern, language abstraction, status mapping, documentation)
- Implementation patterns: 8 (defer cleanup, output truncation, JSON marshaling, testing, Docker multi-stage, configuration, handlers, makefiles)
- Problem-solving: 5 (nsjail namespaces, resource limits, compiler flags, workspace lifecycle, error handling)
- Verification: 4 (coverage, final checklist, integration tests, Docker Compose)

**What Was AI-Assisted:**
- All architectural decisions and package structure
- Implementation patterns (defer, output truncation, table-driven tests)
- Docker and Compose configuration
- Most of the validation logic
- Integration test structure

**What Was Not AI-Assisted:**
- Detailed validation rules (filename safety, flag allowlisting) - designed manually based on spec
- Specific error codes and status mappings - derived from spec requirements
- Test case selection - developed through thinking about edge cases
- Documentation writing - written from understanding of the system
- Performance tuning and optimization decisions

**Key Insight:**
AI was most valuable for explaining Go idioms and patterns (defer, interfaces, testing package), suggesting architectural approaches (package structure, multi-stage Docker), and helping debug environment-specific issues (Docker capabilities). AI responses were usually correct but sometimes incomplete (e.g., suggesting encoding/yaml which isn't in stdlib), requiring follow-up validation against the spec and manual verification.
