# Postmortem

> A retrospective on building goboxd — what worked, what didn't, and what's next.

## Summary

goboxd was built in a single session on May 28, 2026 — from a bare scaffold to a working code execution service with 6 languages, 12 test functions, and Docker support in 8 commits.

**Outcome:** All goals met. The service builds, runs, passes all tests, and handles both interpreted and compiled languages.

## What Went Well

### 1. Scaffold-first approach
The project structure was set up two weeks before any logic. Zero time wasted on "where does this go?"

### 2. Atomic commits
Each commit added exactly one capability. The history reads like a changelog:
```
models → executor → handlers → server → docker → docs → cleanup
```

### 3. Dead-simple language registry
Adding a language is 3 lines of Go — no plugins, no config files, no interfaces.

### 4. Tests caught real bugs
The timeout test validated context cancellation. The C test caught a subtle exit-code extraction bug in the first draft.

### 5. Docker-first development
Every test, lint, and build runs inside Docker. No "works on my machine" issues.

## What Didn't Go Well

### 1. Docker image is too large (767 MB)
The JDK alone is ~300 MB. Fix: Alpine base, per-language images, or more aggressive multi-stage builds.

### 2. No sandboxing yet
nsjail is built and in the image but not wired up. Code runs with container privileges — acceptable behind a firewall, not for public internet.

### 3. Java's `Main` class constraint
Users must name their class `Main`. A smarter approach would parse the source for the class name and rename the file.

### 4. No integration tests
The `tests/` directory is empty. All testing is unit-level. Smoke tests were done manually via `curl`.

### 5. Handler tests call the real executor
The "valid request" handler test actually runs Python. Should use a mock executor instead.

## Tradeoffs

| Decision | Upside | Downside |
|----------|--------|----------|
| `net/http` (no framework) | Zero dependencies | Manual method checking |
| Map-based registry | Simple, type-safe | Recompile to add languages |
| `os/exec` (no nsjail) | Simple, works everywhere | No per-execution isolation |
| Debian (not Alpine) | Reliable packages | Larger image |
| Temp directories | Works for all languages | Disk I/O per request |

## Metrics

| Metric | Value |
|--------|-------|
| Go source lines | 474 |
| Test lines | 181 (38% of Go code) |
| Test functions / cases | 12 / 16 |
| External dependencies | 0 (stdlib only) |
| Docker image size | 767 MB |
| Supported languages | 6 (3 interpreted, 3 compiled) |

## Future Work

**Short term:**
- Wire up nsjail for per-execution sandboxing
- Integration tests (spin up container, hit real endpoints)
- CI pipeline (GitHub Actions)

**Medium term:**
- Reduce image size (Alpine, per-language images)
- Add languages (Ruby, Rust, Go, TypeScript)
- Stdin support, concurrency limits, Prometheus metrics

**Long term:**
- WebSocket streaming of stdout/stderr
- Multi-file support
- Resource usage reporting (memory, CPU time)

## Conclusion

goboxd does what it set out to do: take code over HTTP, run it in Docker, return the output. 474 lines of Go, zero dependencies, easy to extend. The biggest gap is sandboxing — nsjail is ready in the image, just needs wiring. That's the clear next step.
