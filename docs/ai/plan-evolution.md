# Design Evolution: goboxd Project

This document tracks how the design changed from initial conception through final implementation across Milestones 1-14.

---

## [2026-05-01] Initial conception: Monolithic handler vs layered architecture

**What we thought we'd do:**
Single monolithic HTTP handler that parsed requests, validated them, ran builds/tests, and returned results. All logic in one place for simplicity.

**What we actually did:**
Layered architecture with clear separation: API layer (request parsing, validation, error responses), runner layer (build/test orchestration), language registry layer (language definitions), sandbox layer (nsjail integration).

**Why it changed:**
After thinking about extensibility in Stage 2, realized that monolithic approach would require rewriting large sections to add new languages or change sandbox backend. Layered approach allows swapping implementations at each layer without affecting others. Also, the spec requirement to support both interpreted (Python) and compiled (C++) languages naturally suggested different execution paths that needed encapsulation.

---

## [2026-05-02] Initial conception: Switch statement for languages vs interface registry

**What we thought we'd do:**
Define languages in a giant Go switch statement: `case "py3": runPython()` and `case "cpp": runCpp()`.

**What we actually did:**
Created a `Language` interface with methods: `ID()`, `SourceFilename()`, `Run()`, `Build()`, `Limits()`. Implemented this interface for Py3 and Cpp types. Stored implementations in a map-based registry keyed by language ID.

**Why it changed:**
The spec's Stage 2 goal of loading languages from YAML made the switch statement approach obviously wrong. Interface-based design allowed us to keep handler code unchanged while Stage 2 can create YAML-based Language implementations. Also, table-driven testing is much cleaner when languages are data (interface implementations) rather than hardcoded control flow.

---

## [2026-05-03] Initial conception: Inline validation vs separate validate package

**What we thought we'd do:**
Put all validation logic in the HTTP handler: check language, check filenames, check flags, check sizes all in `handleRun()`.

**What we actually did:**
Created `internal/validate/` package with separate functions: `IsValidFilename()`, `ValidateCXXBuildFlags()`, `ValidateLimitOverrides()`. API handlers call these functions.

**Why it changed:**
Handler grew too complex. Separate package made functions independently testable and reusable. Also discovered during testing that validator logic was complex enough to warrant its own test file (`validation_test.go` in api package too). Splitting made tests faster and clearer. Makes Stage 2 easier: can add Java flag validation without touching handler code.

---

## [2026-05-04] Initial conception: Workspace created per language vs per request

**What we thought we'd do:**
Create one workspace directory, write both source and artifact there, use subdirectories for different languages if needed.

**What we actually did:**
Create exactly one workspace per request, regardless of language. Workspace includes source file and artifact (for compiled languages). Workspace is a temporary directory unique per request, created at request start, deleted at request end.

**Why it changed:**
Realizing that workspace is essentially a request-specific sandbox directory, not a language-specific concept. One workspace per request is simpler and matches common containerization patterns (every request gets its own temp directory). Discovered during design that this naturally maps to how nsjail works: nsjail uses chroot into a directory, so one workspace = one chroot = one request.

---

## [2026-05-05] Initial conception: Runtime limits in language definitions vs request-time overrides

**What we thought we'd do:**
Each language has immutable default limits. Users can't change them. Python always runs with 128 MiB memory, C++ always compiles with 5 seconds.

**What we actually did:**
Default limits in language definitions, but requests can override them within reasonable bounds. Request provides optional `build` and `run` objects with optional limit overrides. API validates that overrides are within spec-defined ranges.

**Why it changed:**
During implementation, realized this makes the service much more useful: users might know their code is memory-intensive and need to increase the limit, or they might have simple code and want tighter limits for faster feedback. Spec allowed optional limit overrides in the `/run` request body. Adding this was low complexity (just pointer fields in request struct, validation in the handler) and high value for users.

---

## [2026-05-06] Initial conception: Output truncation at read time vs write time

**What we thought we'd do:**
Let the subprocess write unlimited output, read all of it into a buffer, then truncate the buffer after the fact.

**What we actually did:**
Implemented `cappedBuffer`, a custom `io.Writer` that silently stops accepting writes after N bytes. Subprocess writes to this buffer. Once buffer is full, additional writes are dropped without error.

**Why it changed:**
Reading unlimited output could cause memory exhaustion (DoS). If subprocess writes 1 GB to stdout, reading it all wastes memory. Capped buffer enforces limit at write time: subprocess never fills memory, just fails to write beyond the limit. This is more efficient and safer. Tests verify that truncation is silent (subprocess doesn't error, caller just gets truncated output).

---

## [2026-05-07] Initial conception: All limits hardcoded vs configurable via environment

**What we thought we'd do:**
Hardcode port 8080, jail root /tmp/goboxd, max source size 256 KiB. Users would need to rebuild binary to change.

**What we actually did:**
Created `internal/config/config.go` with defaults, read environment variables `GOBOXD_PORT` and `GOBOXD_JAIL_ROOT` at startup. Resource limits still hardcoded (per spec), but port and jail root are configurable.

**Why it changed:**
Realized that port and jail directory are deployment-specific (different machines might have different temp directory structures, port constraints). Supporting environment variables makes the binary reusable across environments without rebuilding. Limits are fine to hardcode because they're part of the Stage 1 specification, but the service should still be portable.

---

## [2026-05-08] Initial conception: Request-specific status vs aggregate top-level status

**What we thought we'd do:**
Response has `build` object with build status, `tests` array with test statuses. No separate top-level status.

**What we actually did:**
Added `status` field at response root level. Top-level status is computed from build status and all test statuses: if build fails, top-level is "build_failed". If build succeeds but any test fails, top-level reflects the first failure (wrong_output, timeout, etc.). If all pass, top-level is "accepted".

**Why it changed:**
Spec actually required a top-level status field. During implementation noticed that clients reading the response want a quick answer: "did this pass all tests?" Checking build + all tests is tedious; having a top-level status makes this obvious. This small change improved usability without complicating implementation (status.go computes it from build and test results).

---

## [2026-05-09] Initial conception: Docker support optional vs required

**What we thought we'd do:**
Focus on local development (make run). Docker could come later in Stage 2.

**What we actually did:**
Implemented Docker image and Compose file in Milestone 11 (M11), before final verification. Made Docker-based integration tests in M12.

**Why it changed:**
Reviewing the spec, realized that "builds and runs in Docker" is a Stage 1 requirement, not Stage 2. Also, Docker integration tests are valuable for catching environment issues early. Having a Dockerfile also forces thinking about production deployment from the start. And docker-compose.yml makes local testing in a Dockerized environment easy.

---

## [2026-05-10] Initial conception: Single-stage Dockerfile vs multi-stage build

**What we thought we'd do:**
Single Dockerfile: install build tools, download Go, compile everything, end up with a large image including all the build cruft.

**What we actually did:**
Three-stage Docker build: nsjail-builder (compiles nsjail), app-builder (compiles Go binary), runtime stage (slim image with just binaries and runtime dependencies).

**Why it changed:**
Realized that nsjail build tools (autoconf, bison, flex, protobuf compiler) and Go build tools are only needed during build. Final image doesn't need them. Multi-stage build copies just the final binaries into a slim runtime image. This reduces image size from ~800 MiB (if built as single stage) to ~300 MiB. During implementation, also discovered we needed debian:bookworm-slim for runtime (with Python3 and g++ for user code execution), which is much smaller than the full debian:bookworm we needed for build.

---

## [2026-05-11] Initial conception: Error responses as simple strings vs structured error codes

**What we thought we'd do:**
Return errors like `{"error": "Unknown language requested"}`. Simple and readable.

**What we actually did:**
Return structured errors: `{"error": {"code": "unknown_language", "message": "..."}}`. Error code is a machine-readable identifier nested under an `error` key.

**Why it changed:**
Spec defined specific error codes (14 total for HTTP 400 responses). Clients need to distinguish between different error types programmatically. Simple error messages are fine for humans, but machines need structured codes. This pattern is standard in modern APIs (e.g., Stripe, GitHub). Implementing this required adding an error code to each validation failure, but made error handling much cleaner in tests and client code.

---

## [2026-05-12] Initial conception: Test failures as HTTP 500 vs HTTP 200

**What we thought we'd do:**
If user code times out or crashes, return HTTP 500 (server error).

**What we actually did:**
All user-code outcomes (success, compilation failure, runtime error, timeout, wrong output) return HTTP 200 with a failure status in the response body. HTTP 500 is only for actual server failures.

**Why it changed:**
Early design confusion: timeout feels like a server failure, but it's not—the server worked correctly by enforcing the timeout. The user's code is what failed. Spec was clear: "user-code failures are not server failures. Return HTTP 200 with appropriate status." This distinction is important: HTTP status code tells the client whether they can trust the response structure; response body status field tells them what happened with their code. Separation of concerns between HTTP layer and application layer.

---

## [2026-05-13] Initial conception: Unit tests and integration tests mixed vs separated

**What we thought we'd do:**
Put all tests in individual test files next to source files. Integration tests would be in there too.

**What we actually did:**
Unit tests in `_test.go` files in each package (same directory as source). Integration tests in separate `tests/integration/` directory that actually runs the service and sends HTTP requests.

**Why it changed:**
Unit tests run in milliseconds (100ms total for all internal packages). Integration tests are slow (Docker compose up, service startup, HTTP requests, docker compose down = 10+ seconds). Separating them makes it easy to run unit tests quickly during development (`go test ./internal/...`), then run slower integration tests before commit. Also, integration tests need Docker running, so separating them makes the distinction clear. Makefile targets `test` and `integration` support this distinction.

---

## [2026-05-14] Initial conception: nsjail invocation directly vs abstraction

**What we thought we'd do:**
Construct nsjail command strings inline in the runner code, parse nsjail output inline, etc.

**What we actually did:**
Created `internal/sandbox/nsjail.go` with functions: `BuildNsJailCommand()` constructs the command, `ParseNsJailStatus()` parses exit codes and timeout info. Sandbox package owns all nsjail knowledge.

**Why it changed:**
Realized that nsjail knowledge should be encapsulated in one place. If Stage 2 swaps nsjail for a different sandbox backend (seccomp, gVisor, etc.), all changes are in `internal/sandbox/`. Runner package doesn't care how sandboxing is implemented, just that `sandbox.Run()` returns results. This is the strategy pattern—runner is decoupled from sandbox implementation.

---

## [2026-05-15] Initial conception: Resource limits hardcoded for each language vs parametrized

**What we thought we'd do:**
Python3 struct has `WallTimeMs: 3000`, C++ build has `WallTimeMs: 5000`, etc. If limits change, update code and rebuild.

**What we actually did:**
Language interface returns a `Limits` struct. During initialization, Language implementations set their own default limits. Runner uses these limits. If specs change, Language implementations are updated, but interface remains the same.

**Why it changed:**
Realized that limits are part of the language's execution model, not a separate concern. Python should own its default limits, C++ should own its build limits. This makes Stage 2 simpler: if adding Java, Java implementation defines Java limits. Also, this design naturally supports per-language limit overrides at runtime.

---

## [2026-05-16] Initial conception: Single binary vs cmd/goboxd/main.go structure

**What we thought we'd do:**
One main.go file in the root directory. Simple and minimal.

**What we actually did:**
`cmd/goboxd/main.go` - main entrypoint in cmd directory, all implementation in internal/.

**Why it changed:**
This is the standard Go project structure, recommended by project layout conventions. It scales better: if Stage 2 adds additional binaries (goboxd-cli, goboxd-config-validator), they each get their own cmd/ subdirectory. Also signals to users: cmd/ is entry points, internal/ is non-reusable implementation. Even though we only have one binary, this structure was worth getting right early.

---

## [2026-05-17] Initial conception: Errors as panic vs structured error handling

**What we thought we'd do:**
If workspace creation fails, panic. If nsjail is unavailable, panic. Lets errors bubble up naturally.

**What we actually did:**
Every fallible operation returns error. Handler checks errors, returns appropriate HTTP status and response.

**Why it changed:**
HTTP services shouldn't panic in production. Panic crashes the request, might crash the whole service. Proper error handling returns an error response to the client. Also, tests need to verify error paths, which is only possible if errors are returned, not panicked. Go idiom: "errors are values," return and check them.

---

## [2026-05-18] Initial conception: Documentation minimal vs comprehensive

**What we thought we'd do:**
README with quick start. Maybe a comment in the code. That's it.

**What we actually did:**
README (245 lines), docs/api.md (491 lines), docs/architecture.md (539 lines). Detailed comments in code too.

**Why it changed:**
Spec explicitly asked for "readable README" and evaluation criteria included documentation quality. Also, comprehensive docs help with code review: reviewers can understand the design without reading all the code. Writing docs also forced clarity in thinking: if I can't explain a design decision in writing, it's probably unclear. Docs are a design quality signal.

---

## [2026-05-19] Initial conception: Verification manual vs automated

**What we thought we'd do:**
Hand-test each endpoint, write down results on a spreadsheet.

**What we actually did:**
Created integration test suite that covers all endpoints and error cases. Makefile target `make integration` runs them automatically. milestone14.md documents all 21 checklist items with automated verification.

**Why it changed:**
Manual verification is error-prone and doesn't scale. If a refactor breaks something, manual tests won't catch it. Automated tests run consistently every time. Also, having tests as code means they're version-controlled and don't get out of sync with implementation.

---

## [2026-05-20] Initial conception: Configuration immutable vs environment variable overrides

**What we thought we'd do:**
Port is hardcoded to 8080 in the code.

**What we actually did:**
Port defaults to 8080 but can be overridden with `GOBOXD_PORT` environment variable. Jail root defaults to `/tmp/goboxd` but can be overridden with `GOBOXD_JAIL_ROOT`.

**Why it changed:**
Deployment flexibility. In different environments (dev, staging, prod), port and jail directory might be different. Environment variables are the standard way to configure services in Docker and Kubernetes. This small change made the binary deployable without rebuilding.

---

## Summary

**Big shifts:**
1. From monolithic handler to layered architecture (API, runner, language registry, sandbox)
2. From switch statement to interface-based language registry
3. From outputunlimited output to capped buffer (security improvement)
4. From single-stage to multi-stage Docker builds (efficiency)
5. From HTTP 500 for user-code failures to HTTP 200 with status codes (correct semantics)

**Why these changes happened:**
- Better understanding of Go idioms as implementation progressed
- Reviewing the spec more carefully and noticing Stage 2 requirements
- Recognizing patterns from professional experience (interface-based design, layered architecture)
- Thinking about deployability and extensibility from day 1
- Testing revealed edge cases that required design adjustments

**Pattern:**
Most changes moved the design toward better separation of concerns, more testability, and greater extensibility for Stage 2. Each change increased the clarity of "what does each package own?" and "how do we swap implementations?"
