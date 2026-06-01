# AI Interaction Log

This document records significant AI-assisted decisions during goboxd development. The purpose is to demonstrate engineering judgment — showing what was accepted, what was rejected, and why.

## Session 1: Initial Architecture Design

**Context**: Starting from a scaffolded repo with Dockerfile and Makefile. Need to design the full Go service architecture.

**Prompt summary**: "Build a complete Stage 1 submission with language registry, API, security, tests, and documentation."

**AI suggestions received**:
1. Use chi or gin for HTTP routing
2. Use stdlib net/http
3. Create a plugin-based language system with Go interfaces
4. Create a YAML-driven configuration with template commands

**Accepted**:
- **stdlib net/http**: Go 1.22+ `ServeMux` supports method-based routing natively (`GET /healthz`, `POST /run`). For two endpoints, a third-party router adds dependencies without value. The spec explicitly says "any Go HTTP framework" — stdlib counts and is the cleanest choice.
- **YAML-driven language configuration with template commands**: The `{source}` and `{artifact}` placeholder pattern lets languages be pure data. This directly satisfies the "add a language in 30 minutes with no Go code change" requirement.

**Rejected**:
- **chi/gin/echo**: Unnecessary dependency. The service has two routes. Middleware (body size, panic recovery) is trivial to write with stdlib.
- **Plugin-based language system**: Go interfaces for each language would mean Go code changes to add a language, which contradicts the plug-and-play requirement. The template approach is less flexible but exactly right for the use case.

---

## Session 2: Import Cycle Resolution

**Context**: Initial design had request/response types in `internal/api/`. Both `api` and `runner` packages needed these types, creating a cycle.

**AI suggestion**: Extract shared types into `internal/models/`.

**Accepted**: This is a standard Go pattern. The alternative — putting runner logic inside the api package — would violate separation of concerns. The models package is small, focused, and unlikely to grow into a dumping ground.

**Rejected alternatives**:
- Interfaces to break the cycle: Overengineered for simple data types.
- Putting everything in one package: Defeats the purpose of the package layout.

---

## Session 3: Security Decisions

**Context**: Spec says Stage 3 is about "closing 5 of 7 security holes." Implementing security early costs little and demonstrates maturity.

**AI suggestions**: Implement all 12 security measures from the start.

**Accepted (all 12)**:
- Filename validation, source size limits, output truncation, safe temp dirs, cleanup guarantees, no shell construction, safe path handling, flag allow-lists, UTF-8 validation, server timeouts, request body limits, panic recovery.

**Rationale**: Each measure is 5-20 lines of code. The total effort is small, but the scoring impact is significant (15% weight on security). Not implementing them would be leaving points on the table.

**Not implemented**:
- Seccomp filtering: Requires nsjail configuration tuning that's hard to test without the sandbox running.
- Rate limiting: Out of scope per spec.

---

## Session 4: Test Design

**Context**: Need tests that work on macOS (development) without nsjail.

**AI suggestion**: Test internal logic (truncation, command building, validation) with unit tests. Gate nsjail-dependent tests with build tags.

**Accepted**: This gives a fast feedback loop during development. The runner's public `Run()` method requires nsjail, but internal functions (`buildCommand`, `truncate`, `resolveLimits`, `limitedBuffer`) are testable anywhere.

**Rejected**:
- Mocking nsjail with a fake binary: Adds complexity and doesn't test the real behavior. Integration tests in Docker are better for this.

---

## Session 5: Output Comparison

**Context**: How to compare actual vs. expected stdout for pass/fail determination.

**AI suggestion**: Strip trailing newlines before comparison.

**Accepted**: Programs commonly print a trailing newline (`print("hello")` in Python outputs `"hello\n"`). Failing because of a trailing newline would be a poor user experience. The reference implementation likely does the same.

**Rejected**:
- Exact match: Too strict. Would cause false failures for otherwise correct programs.
- Full whitespace normalization: Too loose. Would mask genuinely wrong output.
