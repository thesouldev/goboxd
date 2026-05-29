# Prompt

> The original ask and how it turned into what we built.

## What we asked for

```
A Go HTTP service that builds and runs in Docker
/healthz returns 200
POST /run runs two languages end-to-end: one interpreted (Python, Bash, or Node)
  and one compiled (C, C++, or Java)
Unit tests, a readable README, and a clean commit history
```

## What we got

| Asked | Got |
|-------|-----|
| Go HTTP service | ✅ Built with Go's standard library, no frameworks |
| Builds and runs in Docker | ✅ Multi-stage Dockerfile, `make build && make run` |
| `/healthz` returns 200 | ✅ Simple liveness probe |
| One interpreted language | ✅ Got three — Python, Bash, Node.js |
| One compiled language | ✅ Got three — C, C++, Java |
| Unit tests | ✅ 17 test functions, all passing |
| Readable README | ✅ With curl examples, API docs, language table |
| Clean commit history | ✅ 10 commits, conventional commit format |

## What we added beyond the ask

| Extra | Why |
|-------|-----|
| `/readyz` endpoint | Checks if all runtimes are actually installed — useful for orchestration |
| `languages.yaml` config | So you can add languages without touching Go code |
| `CONTRIBUTING.md` | Makes it easier for others to contribute |
| `--config` and `--addr` flags | Makes the server configurable |
| Graceful shutdown | So Docker can stop the container cleanly |
| Reports directory | This file and others — documenting how and why |

## What we chose not to do

| Skipped | Reason |
|---------|--------|
| nsjail sandboxing | Docker isolation is good enough for v1. nsjail is ready in the image for later. |
| Authentication | Should be handled by a reverse proxy, not the app |
| Rate limiting | Same — infrastructure concern |
| Integration tests | Tested manually with curl. Real integration tests are next. |
| CI/CD | No GitHub Actions yet. `make test` works locally. |
| Streaming output | Not needed for short programs. Maybe later via WebSockets. |

## How we built it

Built in layers, one commit at a time:

```
1. Data types (RunRequest, RunResponse)
2. Executor (compile + run code, capture output)
3. HTTP handler (validate input, call executor, return JSON)
4. Server (wire routes, graceful shutdown)
5. Docker (install language runtimes)
6. Documentation (README, API examples)
7. Cleanup (remove jargon, table-driven tests)
8. YAML config + /readyz (extensible architecture)
```

Each commit is self-contained. Tests pass at every point in the history.

## The key decisions

| Decision | What it means |
|----------|---------------|
| YAML config for languages | Adding Ruby = 3 lines of YAML + install in Dockerfile. No recompile. |
| Standard library only | No web framework. `net/http` is enough for 3 routes. |
| Temp directories per request | Each execution is isolated. No file collisions. Automatic cleanup. |
| 10-second default timeout | Infinite loops get killed. Exit code 124 (same as Unix `timeout`). |
| Docker-first | Everything runs in containers. Works the same everywhere. |
