# Postmortem

## What we asked for

A Go HTTP service that runs code in Docker with tests, docs, and clean commits.

## What we got

A working service with 6 languages, YAML config, readiness probes, 17 tests, and 10 clean commits. Zero external Go dependencies beyond a YAML parser.

## What went well

**1. Building in layers worked.** Models → executor → handlers → server → Docker → docs. Each commit was self-contained. Nothing broke along the way.

**2. YAML config was the right call.** Adding a language is now 3 lines of config + installing the runtime. No Go code changes.

**3. Tests caught real bugs.** The timeout test found that context cancellation wasn't being checked before exit code extraction. The C test caught a missing `libc6-dev` in the Docker image.

**4. Docker-first development.** Everything runs in containers. No "it works on my machine" problems.

## What didn't go well

**1. Docker image is 767 MB.** The JDK alone is ~300 MB. If you don't need Java, that's a lot of wasted space.

**2. No sandboxing.** Code runs with container privileges. A bad program can read env vars, eat memory, or make network requests. nsjail is in the image but not wired up.

**3. Java's class name constraint.** Users have to name their class `Main`. We could parse the source to find the class name, but we didn't.

**4. No integration tests.** We tested manually with curl. The `tests/` directory is still empty.

**5. Handler tests hit real runtimes.** The "valid request" test actually runs Python. It should use a mock.

## What we'd do differently

- Start with the YAML config from the beginning instead of hardcoding first
- Write integration tests alongside the implementation
- Use Alpine instead of Debian to shrink the image
- Mock the executor in handler tests

## Numbers

| Thing | Count |
|-------|-------|
| Go source lines | ~500 |
| Test functions | 17 |
| Languages supported | 6 |
| External dependencies | 1 (yaml.v3) |
| Docker image size | 767 MB |
| Commits | 10 |

## What's next

**Soon:**
- Wire up nsjail for real sandboxing
- Integration tests
- CI pipeline (GitHub Actions)

**Later:**
- Shrink the Docker image
- Add more languages (Ruby, Rust, Go, TypeScript)
- Stdin support
- Concurrency limits
- Prometheus metrics
