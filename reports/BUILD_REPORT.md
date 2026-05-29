# Build Report

> How goboxd was built — from an empty scaffold to a working code execution service.

## Timeline

| Date | Phase | What happened |
|------|-------|---------------|
| May 5, 2026 | **Kickoff** | Initial commit — repo created, license chosen (GPL v3) |
| May 14, 2026 | **Scaffolding** | Project structure laid out: `cmd/`, `internal/`, `tests/`, `docs/`, Dockerfile, Makefile, docker-compose |
| May 28, 2026 | **Implementation** | All features built in a single session — models, executor, handlers, server, Docker, docs |
| May 28, 2026 | **Polish** | Code and docs cleaned up for open-source readiness |

## Build Phases

### Phase 1 — Scaffolding (May 14)

Started with the project layout before writing any logic. This set the structure for everything that followed.

**What was created:**
- `cmd/goboxd/main.go` — minimal server with `/healthz`
- `internal/handlers/health.go` — returns 200 OK
- Empty directories: `executor/`, `models/`, `tests/`, `docs/`
- Multi-stage Dockerfile (nsjail builder → Go builder → Debian runtime)
- `docker-compose.yml` with runtime and tools services
- `Makefile` with `build`, `run`, `test`, `integration`, `lint` targets

**Why this approach:** Go projects benefit from establishing the standard layout (`cmd/` + `internal/`) early. The multi-stage Dockerfile was set up from day one so that all development and testing would happen inside containers — no "works on my machine" issues.

### Phase 2 — Core Implementation (May 28)

Built the full feature set in 6 focused commits, each one self-contained and independently reviewable.

#### Commit 1: Models (`de48149`)
```
1 file changed, 15 insertions(+)
```
Defined `RunRequest` and `RunResponse` as plain Go structs with JSON tags. Kept them in their own package so both handlers and executor can import them without circular dependencies.

#### Commit 2: Executor (`d559099`)
```
2 files changed, 308 insertions(+)
```
The biggest commit — this is the core of the project. Built a language registry (a map of language configs), an `Execute()` function that writes code to a temp dir, optionally compiles it, runs it, and captures the output. Wrote 9 unit tests covering:
- Happy paths (Python, Bash, C)
- Error cases (unsupported language, syntax errors)
- Timeouts (infinite loop with 2-second deadline)
- Edge cases (case-insensitive language lookup)

#### Commit 3: Handlers (`76bcdaf`)
```
3 files changed, 184 insertions(+)
```
Added `POST /run` handler with input validation. Also cleaned up the existing health handler. Wrote handler tests using `httptest` — these don't need real compilers since they test HTTP concerns (status codes, content types, validation).

#### Commit 4: Server Wiring (`90ad75b`)
```
1 file changed, 50 insertions(+)
```
Rewrote `main.go` to use `http.Server` with explicit timeouts (read: 15s, write: 30s, idle: 60s) and graceful shutdown on SIGINT/SIGTERM.

#### Commit 5: Docker Runtimes (`d64ab8e`)
```
1 file changed, 3 insertions(+), 1 deletion(-)
```
Added `python3`, `gcc`, `g++`, `default-jdk-headless`, `nodejs`, and `libc6-dev` to both the builder stage (so tests work) and the runtime stage (so the server can execute code).

#### Commit 6: Documentation (`257d96d`)
```
1 file changed, 100 insertions(+), 27 deletions(-)
```
Rewrote the README with a quick start guide, API reference, curl examples, and a supported languages table.

### Phase 3 — Polish (May 28)

One final commit to clean everything up for open-source readiness.

```
7 files changed, 268 insertions(+), 301 deletions(-)
```

**Changes:**
- Stripped verbose comments that just restated the code
- Used `errors.As` and `strings.NewReplacer` (more idiomatic Go)
- Replaced `interface{}` with `any`
- Converted handler tests to table-driven subtests
- Rewrote README in plain, friendly language
- Added `CONTRIBUTING.md`
- Net result: **−33 lines** while adding a contributor guide

## Commit Strategy

Used [Conventional Commits](https://www.conventionalcommits.org/) throughout:

```
feat(models):    add RunRequest and RunResponse types
feat(executor):  implement language-aware code executor
feat(handlers):  add POST /run endpoint
feat(server):    wire /run route and add graceful shutdown
build(docker):   add language runtimes to runtime and builder stages
docs:            rewrite README with API reference and examples
chore:           remove .gitkeep files from populated directories
refactor:        clean up code and docs for open-source readiness
```

Each commit is atomic — it does one thing, the tests pass at every point in the history, and the commit message explains both *what* and *why*.

## Final Numbers

| Metric | Value |
|--------|-------|
| Go source lines | 474 |
| Total project lines (Go + Markdown + Docker + Make) | 748 |
| Go packages | 4 |
| Test functions | 12 |
| Test subtests (total cases) | 16 |
| Supported languages | 6 |
| Docker image size | 767 MB |
| Commits (excluding initial) | 8 |
