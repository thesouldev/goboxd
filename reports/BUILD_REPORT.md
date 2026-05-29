# Build Report

## What we asked for

A Go HTTP service that:
- Runs inside Docker
- Has a `/healthz` endpoint
- Can run code in interpreted languages (Python, Bash, Node)
- Can run code in compiled languages (C, C++, Java)
- Has unit tests
- Has a readable README
- Has a clean commit history

## What we got

All of the above, plus:
- A `/readyz` endpoint that checks if all runtimes are actually installed
- A YAML config file so you can add languages without touching Go code
- A `CONTRIBUTING.md` for new contributors
- CLI flags (`--config`, `--addr`) for flexibility

## What we did

### Step 1 — Define the data shapes
Created `RunRequest` (language + code) and `RunResponse` (stdout + stderr + exit code).
> 1 file, 15 lines

### Step 2 — Build the executor
The core engine. It takes code, writes it to a temp folder, compiles it (if needed), runs it, captures the output, and cleans up.
> 2 files, 308 lines (including tests)

### Step 3 — Build the HTTP handler
`POST /run` — validates the request, calls the executor, returns JSON.
> 3 files, 184 lines (including tests)

### Step 4 — Wire it up
Connected the routes to the server, added graceful shutdown so Docker can stop it cleanly.
> 1 file, 50 lines

### Step 5 — Add runtimes to Docker
Installed Python, GCC, G++, JDK, and Node in the Docker image so the executor can actually run code.
> 1 file, 3 lines changed

### Step 6 — Write the docs
README with quick start, API examples, and supported languages table.
> 1 file, 100 lines

### Step 7 — Clean everything up
Removed unnecessary comments, shortened function names, converted tests to table-driven style, rewrote README in plain language.
> 7 files, net -33 lines

### Step 8 — YAML config + /readyz
Moved the language list from Go code to `languages.yaml`. Added a readiness probe that checks all runtimes.
> 12 files, +386 lines

## What we didn't do

| Skipped | Why |
|---------|-----|
| nsjail sandboxing | Docker gives us container isolation for now. nsjail is built and ready in the image for later. |
| Authentication | Out of scope — meant to run behind a proxy or in a private network. |
| Rate limiting | Same — better handled by infrastructure (nginx, load balancer). |
| Integration tests | The `tests/` directory exists but is empty. We tested manually with curl. |
| CI pipeline | No GitHub Actions yet. Tests run locally via `make test`. |

## Timeline

| When | What |
|------|------|
| May 5 | Repo created |
| May 14 | Project structure laid out |
| May 28 | Everything built, tested, and documented |
| May 29 | YAML config, /readyz, reports |
