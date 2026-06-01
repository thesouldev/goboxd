# Architectural Decision Records (ADRs): goboxd

This document records non-obvious technical decisions made during goboxd development. Each entry explains the decision, alternatives considered, and rationale.

---

## Layered architecture: API → Runner → Language registry → Sandbox

**Context:**
Early design could have been a monolithic handler, but the spec hinted at Stage 2 needing support for multiple languages and possible sandbox backend swaps. How should the service be structured to allow these changes without rewriting large sections?

**Options considered:**
1. Monolithic handler: Parse request, validate, run build/test, return response—all in one `handleRun()` function.
2. Layered architecture with clear package responsibilities: API layer handles HTTP, runner layer handles orchestration, language layer handles definitions, sandbox layer handles isolation.
3. Plugin system with dynamic loading of language backends.

**Decision:**
Layered architecture with four clear layers: API, Runner, Language Registry, Sandbox.

**Rationale:**
Each layer has one responsibility:
- **API layer** (`internal/api/`): HTTP parsing, validation, error responses. Stateless, trivially testable.
- **Runner layer** (`internal/runner/`): Workspace creation, build/test orchestration, status mapping. Orchestrates the workflow.
- **Language layer** (`internal/language/`): Language definitions (build commands, run commands, limits). Pluggable via interface.
- **Sandbox layer** (`internal/sandbox/`): nsjail integration. Can be swapped for gVisor, seccomp, etc. without affecting other layers.

This design allows:
- Swapping sandbox backend (M2: gVisor)
- Adding new languages (M2: Java, Go, Ruby, etc.)
- Changing language definitions from hardcoded to YAML-loaded (M2)
- Testing each layer independently

Monolithic handler would require rewriting large sections for each of these changes. Plugin system adds complexity for minimal benefit in Stage 1.

---

## Interface-based language registry

**Context:**
The service needs to support multiple languages (Python 3, C++) with different build processes, run commands, and limits. In Stage 1, these are hardcoded. In Stage 2, they'll load from YAML. How to design this so the HTTP layer and runner are unchanged?

**Options considered:**
1. Switch statement: `if language == "py3"` then run Python, else if language == "cpp"` then run C++.
2. Map of structs: `map[string]LanguageConfig` where LanguageConfig has build command, run command, limits.
3. Map of interface implementations: `map[string]Language` where Language is an interface with methods `Build()`, `Run()`, `Limits()`.

**Decision:**
Map of interface implementations.

**Rationale:**
- Switch statement is not testable without refactoring. Also, adding languages in Stage 2 requires modifying handler code.
- Map of structs works but conflates data (the config) with behavior (how to run the language). This makes Stage 2 harder: YAML can define build/run commands, but not runtime behavior.
- Map of interface implementations separates data from behavior. Language interface has methods:
  - `ID()`: language identifier
  - `SourceFilename()`: default source file name
  - `Build()`: runs the build step (Python returns no-op, C++ compiles)
  - `Run()`: runs the compiled/source code
  - `Limits()`: returns resource limits for this language
  
In Stage 1, Py3 and Cpp types implement this interface. In Stage 2, a YAML-loaded Language type can also implement it, and the rest of the codebase doesn't change.

This pattern also makes testing natural: mock a Language implementation for testing.

---

## Separation of validation and execution

**Context:**
The handler needs to validate requests (language exists, filenames are safe, source size is OK) and execute user code (build, test). Some validations might fail, some executions might fail. HTTP status codes need to differ: 400 for validation failures, 200 for execution failures.

**Options considered:**
1. Do all validation in the handler inline (simple, but handler gets long).
2. Call a Validate function that validates everything and returns errors.
3. Separate sync validation (request parsing, checks that don't require execution) from async execution. Return 400 only for validation errors, 200 for execution outcomes.

**Decision:**
Option 3: Separate sync validation and execution.

**Rationale:**
- Option 1 makes handlers long and hard to test validation independently.
- Option 2 works but doesn't address the HTTP semantics issue. If validation fails during execution (e.g., filename check during workspace creation), what HTTP status?
- Option 3 separates concerns cleanly:
  - **Synchronous validation** (in API handler): Happens before execution starts. Rejects malformed requests (unknown language, unsafe filename, oversized source). Returns HTTP 400.
  - **Async execution** (in runner): Runs user code. Outcomes (success, wrong output, timeout, crash) are not server errors. Returns HTTP 200 with failure status in response body.
  - **Unexpected errors** (workspace creation fails, nsjail unavailable): These are server errors. Return HTTP 500.

This separation makes error semantics clear: HTTP status codes describe whether the server worked correctly; response body status describes what happened with the user's code.

Implemented in `internal/api/validation.go` (sync validation functions) and `internal/api/handlers.go` (orchestration).

---

## Capped buffer for output truncation

**Context:**
The spec limits captured stdout and stderr to 64 KiB each. During test execution, the subprocess might try to write gigabytes to stdout. How to enforce this limit without reading gigabytes into memory?

**Options considered:**
1. Let subprocess write unlimited output, read all of it, then truncate. (Simple but wasteful and potential DoS.)
2. Use a command-line tool to limit output (e.g., `head -c 65536`). (Adds dependency and shell complexity.)
3. Implement a custom `io.Writer` that stops accepting writes after N bytes. (More code, but safe and testable.)

**Decision:**
Custom `io.Writer` wrapper: `cappedBuffer`.

**Rationale:**
- Option 1 is vulnerable to DoS: subprocess can exhaust memory by writing large output.
- Option 2 adds pipeline complexity and makes testing harder.
- Option 3: `cappedBuffer` wraps `bytes.Buffer` and enforces the cap:
  - Tracks bytes written
  - Silently drops writes beyond the cap (subprocess doesn't error, just stops being heard)
  - Implements `io.Writer` interface, so it can be used anywhere stdout/stderr is redirected

Testing is trivial: write 100 bytes to a 10-byte buffer, verify that it contains exactly 10 bytes and doesn't error.

This pattern scales: if Stage 2 adds stdin limiting, use the same pattern.

Implemented in `internal/runner/output.go`. Tests in `internal/runner/output_test.go`.

---

## Validation of filenames for security

**Context:**
Users submit `source_filename` and `artifact_filename`. We create files with these names inside the workspace. Path traversal attacks use names like `../../../etc/passwd`. How to validate that filenames are safe?

**Options considered:**
1. No validation—trust users (unsafe).
2. Check that filename doesn't contain `/` or `..` (basic but incomplete).
3. Conservative allowlist of safe characters (letters, digits, `-`, `_`, `.`) plus checks for `.` prefix and `.` / `..`. (Conservative and complete.)

**Decision:**
Conservative allowlist with additional checks.

**Rationale:**
- Option 1 is unsafe. Users could try path traversal, and the service would create files outside the workspace.
- Option 2 might miss edge cases. Doesn't check `.` prefix (could create hidden files), doesn't enforce length.
- Option 3:
  - Allowlist restricts to alphanumeric, `-`, `_`, `.` (safe for file names and common for code)
  - Reject names starting with `.` (prevents `.ssh`, `.bashrc`, hidden files)
  - Reject `.` and `..` (prevents traversal)
  - Enforce max length 128 chars (prevents unbounded file names)
  - Use regex for simplicity: `^[a-zA-Z0-9._-]{1,128}$` with additional checks

This conservative approach is appropriate for a service running untrusted code. If Stage 2 needs more flexible names, the validation logic is isolated in one place.

Implemented in `internal/validate/filename.go`. Tests in `internal/validate/filename_test.go` cover all edge cases: valid names, traversal attempts, hidden files, empty strings, over-length.

---

## Exact allowlist for C++ compiler flags

**Context:**
Users can pass compiler flags to g++ via `build.flags`. Arbitrary flags are dangerous: `-fexec` could execute code at compile time, malicious flags could read system files. How to prevent this?

**Options considered:**
1. No flag restriction (unsafe).
2. Blocklist: Reject known-bad flags (incomplete—new bad flags emerge).
3. Regex allowlist: Allow patterns like `-O[0-3]` (risky—patterns are hard to get right).
4. Exact allowlist: Maintain a list of safe flags (conservative, explicit).

**Decision:**
Exact allowlist.

**Rationale:**
- Option 1 is unsafe. Flags can execute code, read files, etc.
- Option 2 is incomplete. New versions of g++ add new flags, some possibly dangerous.
- Option 3 seems appealing but is risky. For example, a pattern like `-W.*` would match `-Wexec` if that existed. Whitespace in flag patterns (e.g., `-O 3` vs `-O3`) could be misunderstood. Not worth the risk.
- Option 4:
  - Explicit list of safe flags: `-O0`, `-O1`, `-O2`, `-O3`, `-Wall`, `-Wextra`, `-std=c++17`, `-std=c++20`
  - Each flag is harmless or well-understood
  - Easy to audit and justify
  - Easy to expand in Stage 2: just add flags to the list

Allowlist is in `internal/validate/flags.go`. Tests verify: allowed flags pass, disallowed flags fail, empty list passes (no flags required).

---

## Resource limit overrides with bounds

**Context:**
Default limits (3s wall time, 128 MiB memory for Python) are reasonable for most code. But some users might have code that needs more memory, or want stricter limits for faster feedback. How to allow overrides safely?

**Options considered:**
1. No overrides—fixed limits (simple but inflexible).
2. Unbounded overrides—users can request 1 second wall time or 1 TB memory (unsafe DoS risk).
3. Optional overrides within spec-defined bounds—users can request different limits, but within reasonable min/max values.

**Decision:**
Optional overrides within bounds.

**Rationale:**
- Option 1 is inflexible. Different workloads have different needs.
- Option 2 is unsafe. Users could request unlimited memory (DoS) or 1ms wall time (all requests timeout).
- Option 3:
  - Request includes optional `build` and `run` objects with optional limit overrides
  - Validation checks that overrides are within bounds:
    - Wall time: 100–60,000 ms (100 ms minimum to allow some execution, 60s maximum for practical limits)
    - Memory: 16–2,048 MiB (16 MiB minimum for simple programs, 2 GB maximum for heavy workloads)
    - Processes: 1–256 (1 minimum for the main process, 256 maximum for parallel execution)
  - If no override provided, use language defaults

Bounds are conservative but allow reasonable flexibility. Implemented in `internal/runner/limits.go`. Tests verify: nil overrides use defaults, valid overrides accepted, out-of-range overrides rejected.

---

## Defer-based cleanup for workspace lifecycle

**Context:**
Each request creates a temporary workspace directory, writes files to it, builds/tests inside it, then deletes it. The workspace must be cleaned up even if build fails, test times out, or any other error occurs.

**Options considered:**
1. Manual cleanup at the end of the handler (error-prone—easy to miss cleanup on error paths).
2. Try-finally pattern (not idiomatic in Go; Go doesn't have try-finally).
3. Deferred cleanup function (idiomatic Go; cleanup guaranteed to run).

**Decision:**
Deferred cleanup.

**Rationale:**
- Option 1 is error-prone. If the handler returns early on error, cleanup code after the build/test might not run.
- Option 2 isn't available in Go.
- Option 3: `defer os.RemoveAll(workspace)` immediately after workspace creation. Go's `defer` statement queues the cleanup function to run when the surrounding function returns, regardless of exit path (return, panic, error).

Pattern in `internal/runner/runner.go`:
```go
workspace, err := CreateWorkspace(cfg.JailRoot)
if err != nil {
    return nil, err
}
defer os.RemoveAll(workspace)
// ... build, test, etc.
// Cleanup always runs, even if build fails or test times out.
```

This is the idiomatic Go pattern for resource cleanup.

---

## HTTP status codes: 400 for invalid requests, 200 for execution failures, 500 for server errors

**Context:**
The service needs to return different HTTP status codes for different failure modes. What status code should timeout return? What about compilation failure? What about "unknown language"?

**Options considered:**
1. HTTP 500 for all failures (unclear—doesn't distinguish user-code failures from server errors).
2. HTTP 400 for all failures (misleading—doesn't distinguish validation failures from execution failures).
3. Distinguish: 400 for invalid requests, 200 for execution failures, 500 for server errors.

**Decision:**
Option 3: 400, 200, 500.

**Rationale:**
HTTP status codes describe *how well the server worked*, not *what happened with the user's code*:
- **HTTP 400 (Bad Request)**: Request is invalid (unknown language, unsafe filename, oversized source, disallowed flags). Server couldn't execute because the request doesn't make sense.
- **HTTP 200 (OK)**: Request is valid, server executed it correctly. User's code might have failed (timeout, wrong output, crash), but that's in the response body status, not the HTTP status.
- **HTTP 500 (Internal Server Error)**: Server failed (workspace creation failed, nsjail unavailable, disk error). Not the user's fault.

This distinction is important:
- Client code can use HTTP status to decide: retry? (500 = yes, 400 = no, 200 = read response status)
- Response body status tells what happened with the user's code
- Monitoring can alert on 500 (actual server problems) but not 400 (user error) or 200 (expected execution).

Implemented in `internal/api/handlers.go`. Validation errors return 400, execution outcomes return 200, unexpected errors return 500.

---

## Multi-stage Docker build

**Context:**
The service depends on nsjail (requires build tools: autoconf, bison, flex, protobuf compiler) and Go (requires Go compiler). The final image needs only nsjail binary and Go binary, plus runtime dependencies (Python3, g++, libc). How to avoid including build-only tools in the final image?

**Options considered:**
1. Single-stage build: Install all build tools, compile everything, end up with large image (~800 MiB).
2. Multi-stage build: First stage compiles nsjail and Go separately, second stage copies just the binaries (~300 MiB).
3. Two separate images: One for nsjail build, one for app build (complex CI/CD).

**Decision:**
Multi-stage build.

**Rationale:**
- Option 1 wastes disk space and image transfer time. Serves no purpose in production—build tools aren't needed at runtime.
- Option 2: Three stages:
  1. `nsjail-builder`: Starts with debian:bookworm (has build tools). Compiles nsjail. Output: `/out/nsjail` binary.
  2. `app-builder`: Starts with golang:1.22-bookworm. Downloads dependencies, compiles Go app. Output: `/out/goboxd` binary.
  3. `runtime`: Starts with debian:bookworm-slim (small, just libc + package manager). Copies nsjail and goboxd binaries from previous stages. Installs runtime dependencies (Python3, g++, libc).
- Option 3 adds complexity for minimal benefit.

Multi-stage build reduces final image size by ~3x, saves bandwidth, reduces deployment time. Also separates build concerns: each stage is self-contained and understandable.

Implemented in `Dockerfile`. Build time ~2 minutes (cached), image size ~300 MiB.

---

## Docker Compose for local development and testing

**Context:**
The service depends on nsjail and resource limits that are hard to test locally on macOS (especially nsjail, which requires Linux namespaces). How to test the service in an environment close to production?

**Options considered:**
1. Develop entirely on Linux VM or EC2 instance (slow iteration, hard setup).
2. Test only in CI/CD (long feedback loop).
3. Use Docker Compose locally to spin up service + dependencies (fast feedback, environment matches production).

**Decision:**
Docker Compose for local development and integration testing.

**Rationale:**
- Option 1 is slow and requires maintaining infrastructure.
- Option 2 has long feedback loop (push, wait for CI/CD).
- Option 3: `docker-compose.yml` defines the service with all dependencies:
  - Build context (uses local Dockerfile)
  - Port mapping (localhost:8080 → container:8080)
  - Environment variables (GOBOXD_PORT, GOBOXD_JAIL_ROOT)
  - Named volume for workspace isolation
  - Restart policy for reliability
  
Tests can use `docker compose up -d`, wait for service readiness, send requests, then `docker compose down`.

This makes integration tests realistic: the service runs in Docker, same as production.

Implemented in `docker-compose.yml`. Integration tests use it in `Makefile` target `integration`.

---

## Package structure: cmd, internal, docs, tests

**Context:**
Early goboxd was a single main.go with all code. Where should new packages go? What's the best structure?

**Options considered:**
1. Single main.go, no packages (doesn't scale).
2. Flat structure: all packages at root level (confusing).
3. Standard Go layout: cmd/, internal/, docs/, tests/ (clear and scalable).

**Decision:**
Standard Go layout.

**Rationale:**
- Option 1 doesn't scale. As new packages are added, the repository gets cluttered.
- Option 2 is unclear. Users don't know which packages are safe to import (all? some?).
- Option 3 (standard Go layout):
  - `cmd/goboxd/`: Executable entrypoint. Small, contains only main(). Easy to add more binaries (goboxd-cli, etc.).
  - `internal/`: Non-reusable implementation. Users (or Stage 2) can't import these packages; they're internal to this service.
  - `docs/`: Documentation (README, API spec, architecture, AI logs).
  - `tests/`: Integration tests and sample requests. Separate from `internal/...` tests.

This structure signals intent: `cmd/` is for entry points, `internal/` is for implementation, `docs/` is for documentation.

Implemented from the start (Milestone 1).

---

## Summary of Key ADRs

| ADR | Decision | Why |
|---|---|---|
| Layered architecture | API → Runner → Language → Sandbox | Allows swapping implementations without rewriting |
| Interface-based language registry | `map[string]Language` with interface | Makes Stage 2 (YAML loading) transparent to handlers |
| Capped buffer | Custom `io.Writer` that stops at N bytes | Safe from DoS (prevents memory exhaustion) |
| Filename validation | Exact character allowlist | Closes path traversal attacks |
| Compiler flags | Exact allowlist (not patterns) | Prevents accidental mismatches in regex patterns |
| Resource limit overrides | Optional, with bounds | Flexibility without DoS risk |
| Defer-based cleanup | `defer os.RemoveAll()` | Guaranteed cleanup on all exit paths |
| HTTP status semantics | 400/200/500 split | Clear distinction between server errors and user-code failures |
| Multi-stage Docker | 3 stages (nsjail, app, runtime) | 3x smaller image, no build tools in final image |
| Standard Go layout | cmd/, internal/, docs/, tests/ | Clear intent, scalable structure |

Each decision prioritized simplicity, testability, and extensibility. Rationales reference specific Stage 2 requirements to justify design choices that might seem over-engineered for Stage 1 alone.
