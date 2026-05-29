# Prompt

> The original ask and how I turned it into what I built.

## The original ask

```
A Go HTTP service that builds and runs in Docker
/healthz returns 200
POST /run runs two languages end-to-end: one interpreted (Python, Bash, or Node)
  and one compiled (C, C++, or Java)
Unit tests, a readable README, and a clean commit history
```

## What I delivered

| Asked for | What I built |
|-----------|-------------|
| Go HTTP service | ✅ Built with Go's standard library, no frameworks |
| Builds and runs in Docker | ✅ Multi-stage Dockerfile, `make build && make run` |
| `/healthz` returns 200 | ✅ Simple liveness probe |
| One interpreted language | ✅ Went with three — Python, Bash, Node.js |
| One compiled language | ✅ Went with three — C, C++, Java |
| Unit tests | ✅ 17 test functions, all passing |
| Readable README | ✅ With curl examples, API docs, language table |
| Clean commit history | ✅ 11 commits, conventional commit format |

## What I added beyond the ask

| Extra | Why I added it |
|-------|---------------|
| `/readyz` endpoint | I wanted a proper readiness probe that checks if runtimes are actually installed |
| `languages.yaml` config | So I can add languages without recompiling — better for open source |
| `CONTRIBUTING.md` | Makes it easier for others to contribute |
| `--config` and `--addr` flags | Makes the server configurable without changing code |
| Graceful shutdown | So Docker can stop the container cleanly |
| Reports directory | To document how and why I built things the way I did |

## What I chose not to build

| Skipped | My reasoning |
|---------|-------------|
| nsjail sandboxing | Docker isolation is enough for v1. nsjail is ready in the image for when I need it. |
| Authentication | Should be handled by a reverse proxy, not baked into the app |
| Rate limiting | Infrastructure problem, not an app problem |
| Integration tests | I tested manually with curl. Automated integration tests are next on my list. |
| CI/CD | `make test` works locally. GitHub Actions is on the roadmap. |

## How I built it

I built it in layers, one commit at a time:

```
1. Data types (RunRequest, RunResponse)
2. Executor (compile + run code, capture output)
3. HTTP handler (validate input, call executor, return JSON)
4. Server (wire routes, graceful shutdown)
5. Docker (install language runtimes)
6. Documentation (README, API examples)
7. Cleanup (simpler code, table-driven tests)
8. YAML config + /readyz (extensible architecture)
```

Each commit is self-contained. Tests pass at every point in the history.

## Where I used AI

I used AI as a pair programmer for the complex parts:
- The `syscall.WaitStatus` exit code extraction
- Graceful shutdown signal handling
- Idiomatic Go patterns I wasn't sure about
- Structuring the YAML config loader and readiness probe

Everything else — architecture, design decisions, project structure, testing strategy — was my own work.

## Key decisions

| Decision | Why |
|----------|-----|
| YAML config for languages | Adding Ruby = 3 lines of YAML + install in Dockerfile |
| Standard library only | No web framework needed for 3 routes |
| Temp directories per request | Isolated execution, automatic cleanup |
| 10-second default timeout | Infinite loops get killed. Exit code 124. |
| Docker-first | Works the same everywhere, no setup needed |
