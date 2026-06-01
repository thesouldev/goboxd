# Plan Evolution

This document tracks how the implementation plan evolved during development.

## Initial Plan

The initial plan laid out 10 phases:
1. Server bootstrap + /healthz
2. Language registry
3. API types + validation
4. Execution engine
5. POST /run handler wiring
6. Tests
7. Docker updates
8. Documentation
9. AI documentation
10. Final verification

## Changes During Execution

### Phases 1-5 Merged

The initial plan called for 5 separate commits building up functionality. During implementation, it became clear that phases 1-5 were tightly coupled — the handler imports the runner, which imports the models, which are defined by the API contract. Building them separately would have resulted in intermediate states that don't compile.

**Decision**: Implement all core packages in one pass, verify compilation, then commit as a single unit.

**Impact**: One larger initial commit instead of five small ones. The commit message documents all the components. Subsequent commits (tests, Docker, docs) are clean and independent.

### Import Cycle Discovery

The original plan placed request/response types in `internal/api/`. During implementation, this created a cycle:
- `api` → `runner` (handler calls runner)
- `runner` → `api` (runner returns api.RunResponse)

**Resolution**: Created `internal/models/` to hold shared types. This wasn't in the original plan but is a standard Go pattern.

### Security Implemented With Core, Not As Separate Phase

The original plan didn't have a separate security implementation phase — security measures were woven into the relevant packages from the start. Filename validation lives in `validation.go`, output truncation in `runner.go`, body limits in `router.go`.

**Rationale**: Security shouldn't be an afterthought. Implementing it alongside the core logic ensures it's tested together and never "forgotten."

## Final Structure

The actual commit sequence:
1. `feat: implement core service with language registry and sandbox execution`
2. `test: add comprehensive unit tests for all packages`
3. `build: add python3 and g++ to runtime Docker image`
4. `docs: add architecture, API, and security documentation`
5. `docs: add AI interaction logs and ADRs`
