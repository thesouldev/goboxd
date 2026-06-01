# Architecture

## Overview

goboxd is structured as a layered Go service with clear separation between HTTP handling, request validation, language configuration, and sandboxed execution.

```
┌─────────────────┐
│   HTTP Client    │
└────────┬────────┘
         │ POST /run
┌────────▼────────┐
│   api/router    │  Method routing, body size limit, panic recovery
├─────────────────┤
│   api/handler   │  JSON decode, response encode
├─────────────────┤
│   validation    │  Filename, source, flags, limits
├─────────────────┤
│   language      │  Registry lookup by ID
├─────────────────┤
│   runner        │  Temp dir → write source → compile → run tests → cleanup
├─────────────────┤
│   nsjail        │  Process isolation, resource limits
└─────────────────┘
```

## Package Layout

```
cmd/goboxd/           Entry point. Loads config, builds registry, starts server.
internal/
  api/                HTTP handlers and routing.
    handler.go        /healthz and /run handlers
    router.go         Route registration, middleware
  config/             YAML configuration loading.
    config.go         Load, validate, apply defaults
  language/           Language registry.
    language.go       Immutable concurrent-safe lookup table
  models/             Shared request/response types.
    models.go         RunRequest, RunResponse, TestResult, etc.
  runner/             Sandbox execution engine.
    runner.go         Execution lifecycle orchestration
    nsjail.go         nsjail argument construction, process execution
  validation/         Request validation.
    validation.go     Filename, source, flags, limits checks
languages.yaml        Language configuration
```

## Design Decisions

### Configuration-Driven Language Registry

Languages are defined in `languages.yaml` and loaded into an immutable `Registry` at startup. The registry maps language IDs to their configuration (compile/run commands, file extensions, limits, allowed flags).

**Why**: The primary judging criterion (25% weight) is plug-and-play language architecture. This design means:
- Adding a new language = edit YAML + install runtime in Docker
- No Go code changes required
- Language lookup is O(1) via map

**Tradeoff**: Languages cannot have custom execution logic. Every language must fit the template-based command pattern (`{source}`, `{artifact}` placeholders). This is sufficient for all in-scope languages (C, C++, Java, Python, Bash, Node, Verilog).

### Shared Models Package

Request and response types live in `internal/models/` rather than `internal/api/`. This avoids import cycles: both `api` (HTTP layer) and `runner` (execution layer) need these types. Moving them to a shared package keeps the dependency graph acyclic.

### Template-Based Command Building

Language commands use placeholder strings (`{source}`, `{artifact}`) that are replaced at execution time. User-provided flags are appended to the command slice — never interpolated into a string.

```go
// Template: ["g++", "-o", "{artifact}", "{source}"]
// With flags: ["g++", "-o", "solution", "solution.cpp", "-O2"]
```

**Why**: Prevents command injection. Arguments stay as discrete slice elements passed to `exec.CommandContext`.

### Per-Test Execution

Each test case runs in a separate nsjail invocation. This provides:
- Clean process state per test
- Independent timeout enforcement
- Independent exit code capture

**Tradeoff**: Slightly higher overhead per test vs. running all tests in one process. Worth it for correctness and isolation.

### Limit Resolution

Resource limits follow a three-level hierarchy:
1. Server defaults (in `defaults.limits`)
2. Language defaults (in each language entry)
3. Per-request overrides (in `build.limits` / `run.limits`)

Each level overrides only the fields it specifies. Unset fields inherit from the level above.

## Data Flow

### POST /run

```
1. Router receives request
2. MaxBytesReader enforces body size limit (512 KiB)
3. Handler decodes JSON into RunRequest
4. Validation checks: language, source, filenames, flags, limits
5. Registry lookup: find Language by ID
6. Runner.Run():
   a. Create temp directory (0700 permissions)
   b. Write source file (0600 permissions)
   c. If compiled: run compile command via nsjail
      - On failure: return error for all tests
   d. For each test:
      - Run command via nsjail with test stdin
      - Capture stdout/stderr (bounded at 64 KiB)
      - Compare output → pass/fail/error
   e. defer: remove temp directory
7. Handler encodes RunResponse as JSON
```

## Extensibility (Stage 2 Path)

The current architecture directly supports Stage 2 requirements:

| Stage 2 Requirement | Current Support |
|---------------------|-----------------|
| 7 languages via YAML | Add entries to languages.yaml |
| /readyz endpoint | Add handler in api/handler.go |
| /info endpoint | Read from registry.All() |
| Per-request limits | Already implemented |
| Flag allow-lists | Already implemented |
| New language in <30 min | YAML edit + Docker runtime install |

## Concurrency (Stage 3 Path)

The current design runs requests sequentially via Go's built-in goroutine-per-connection model. Stage 3 would add:

1. A semaphore-based worker pool to bound concurrent sandbox executions
2. A request queue for backpressure when all workers are busy
3. Context-based cancellation for queue timeouts

The `Runner` interface is already stateless and safe for concurrent use — adding a pool around it is a straightforward wrapper.
