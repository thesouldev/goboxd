# Postmortem

## What I set out to build

A Go HTTP service that runs code in Docker with tests, docs, and clean commits.

## What I delivered

A working service with 6 languages, YAML config, readiness probes, 17 tests, and clean commit history. One external dependency (YAML parser).

## What went well

**1. Building in layers.** I built it one piece at a time — models, executor, handlers, server, Docker, docs. Each commit was self-contained and tests passed at every step.

**2. YAML config was the right call.** I initially hardcoded the languages in Go, but later moved them to a YAML file. Adding a language is now just config — way better for an open-source project.

**3. Tests caught real bugs.** The timeout test found an issue with how I was checking context cancellation. The C test caught a missing `libc6-dev` in the Docker image. Glad I wrote them.

**4. Docker-first.** Everything runs in containers from the start. No environment surprises.

## What didn't go well

**1. Docker image is 767 MB.** The JDK is huge. If I didn't need Java, the image would be way smaller. Something to optimize later.

**2. No sandboxing.** Code runs with container privileges. A bad program could read env vars or eat all memory. nsjail is in the image but I haven't wired it up yet.

**3. Java's class name thing.** Users have to name their class `Main`. I know I could parse the source to find the class name, but I kept it simple for now.

**4. No integration tests.** I tested with curl manually. The `tests/` directory is still empty.

**5. Some tests are too coupled.** The handler test for "valid request" actually runs Python through the executor. It should use a mock. I'll refactor that.

## What I'd do differently next time

- Start with YAML config from the beginning instead of hardcoding then refactoring
- Write integration tests alongside the code
- Use Alpine to shrink the image
- Mock the executor in handler tests from day one

## Where AI helped

I used AI as a coding assistant for the trickier parts:
- Exit code extraction with `syscall.WaitStatus` and `errors.As`
- Graceful shutdown signal handling pattern
- Suggesting idiomatic Go patterns (table-driven tests, `strings.NewReplacer`)
- Structuring the YAML config loader
- The readiness probe logic

The architecture, design decisions, and overall structure were mine. AI helped me write cleaner code faster.

## Numbers

| Thing | Count |
|-------|-------|
| Go source lines | ~500 |
| Test functions | 17 |
| Languages | 6 |
| External dependencies | 1 (yaml.v3) |
| Docker image size | 767 MB |
| Commits | 11 |

## What's next

**Soon:**
- Wire up nsjail
- Integration tests
- CI with GitHub Actions

**Later:**
- Shrink the Docker image
- More languages (Ruby, Rust, Go, TypeScript)
- Stdin support
- Concurrency limits
