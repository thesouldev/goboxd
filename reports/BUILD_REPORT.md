# Build Report

## What I wanted to build

A Go HTTP service that:
- Runs inside Docker
- Has a `/healthz` endpoint
- Can run code in interpreted languages (Python, Bash, Node)
- Can run code in compiled languages (C, C++, Java)
- Has unit tests, a readable README, and clean commits

## What I ended up with

All of the above, plus:
- A `/readyz` endpoint that checks if all runtimes are installed
- A YAML config file so I can add languages without touching Go code
- A `CONTRIBUTING.md` for future contributors
- CLI flags (`--config`, `--addr`) for flexibility

## How I built it

### Step 1 — Scaffolding
I started by laying out the project structure — `cmd/`, `internal/`, `tests/`, `docs/` — along with the Dockerfile, Makefile, and docker-compose. I wanted everything containerized from the start so there'd be no environment issues later.

### Step 2 — Data types
I defined `RunRequest` (language + code) and `RunResponse` (stdout + stderr + exit code). Simple structs with JSON tags. Kept them in their own package to avoid circular imports.

### Step 3 — The executor
This was the core of the project. I built a language registry and an `Execute()` function that writes code to a temp folder, compiles it if needed, runs it, and captures the output. I used AI to help with the exit code extraction logic (`syscall.WaitStatus`) and the context-based timeout handling since those are tricky to get right.

### Step 4 — HTTP handlers
I wrote the `POST /run` handler with input validation — checking method, JSON parsing, required fields, and language support. I also wrote tests using `httptest`. Straightforward Go HTTP stuff.

### Step 5 — Server wiring
I connected the routes, added graceful shutdown with `signal.Notify`, and set up server timeouts (read/write/idle). I used AI as a reference for the graceful shutdown pattern.

### Step 6 — Docker runtimes
I added Python, GCC, G++, JDK, and Node to both the builder and runtime stages of the Dockerfile so the executor can actually run code.

### Step 7 — Documentation
I wrote the README with a quick start guide, API reference, and curl examples. Later I cleaned it up to be less jargony and more welcoming for an open-source project.

### Step 8 — Code cleanup
I went through every file and stripped unnecessary comments, shortened function names, used `errors.As` instead of type assertions, and converted the handler tests to table-driven subtests. AI helped me spot the idiomatic Go patterns I should be using.

### Step 9 — YAML config + /readyz
I moved the language registry from hardcoded Go to a `languages.yaml` file. This was a bigger refactor — I had to add a YAML parser dependency, create a `LoadConfig()` function, and update all the tests. I also added a `/readyz` endpoint that checks if all runtimes are on PATH. AI helped with structuring the config loader and the readiness probe logic.

## What I chose not to build (yet)

| Skipped | Why |
|---------|-----|
| nsjail sandboxing | Docker isolation is enough for now. nsjail is built and ready in the image for later. |
| Authentication | Better handled by a reverse proxy |
| Rate limiting | Infrastructure concern, not app concern |
| Integration tests | Tested manually with curl. Automated integration tests are next. |
| CI pipeline | `make test` works locally. GitHub Actions is on the roadmap. |

## Timeline

| When | What |
|------|------|
| May 5 | Created the repo |
| May 14 | Laid out the project structure |
| May 28 | Built everything, tested, documented |
| May 29 | Added YAML config, /readyz, wrote reports |
