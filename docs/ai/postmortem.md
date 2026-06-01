# Stage 1 Postmortem

Written after completing the Stage 1 PR. This is a reflection on what worked, what didn't, and what we'd change.

---

## What we thought would be hard that turned out to be easy

**Go's standard library for HTTP.** We expected `net/http` to be clunky compared to frameworks we'd used before (Flask, Express). It wasn't. The handler signature `func(w http.ResponseWriter, r *http.Request)` is simple. JSON encoding with struct tags just works. We didn't miss having a router library for two endpoints.

**Output truncation.** We expected capping stdout/stderr to be fiddly—worrying about partial UTF-8 sequences, buffering strategies, etc. Turned out a 20-line `cappedBuffer` struct that implements `io.Writer` covered everything. The `io.Writer` interface made it drop-in compatible with `exec.Cmd`'s `Stdout` and `Stderr` fields.

**Filename validation.** A regex plus three additional checks (no `.` prefix, not `.` or `..`, length cap) handled all the path traversal cases we could think of. We expected to need something more involved, like `filepath.Clean` plus path prefix checks, but the conservative allowlist approach was simpler and more obviously correct.

---

## What we thought would be easy that turned out to be hard

**Getting nsjail to work inside Docker.** This was the single biggest time sink. nsjail needs Linux capabilities (`CAP_SYS_ADMIN`, `CAP_SYS_CHROOT`, etc.) that Docker strips by default. The failure mode is silent: nsjail runs, returns zero output, no error message. We spent over two hours adding verbose logging, checking binary paths, and inspecting mount points before realizing it was a capabilities issue. The fix was 12 lines of YAML in `docker-compose.yml`, but finding those 12 lines cost a full afternoon.

**The boundary between "request error" and "execution error."** The spec is clear about this in principle (400 for bad requests, 200 for code failures), but edge cases kept appearing. If a user submits a valid request but the workspace directory can't be created because the disk is full, is that a 400 or a 500? (500—it's a server failure.) If a user submits valid C++ that compiles but segfaults, is that a 200 or a 500? (200—it's a user-code outcome.) These distinctions seem obvious in retrospect but required careful thought during implementation.

**Go's error handling verbosity.** Every function that can fail returns `(result, error)`, and the caller checks `if err != nil`. For a chain of five operations (create workspace → write source → build → run tests → cleanup), that's five error checks. It's tedious but forces you to think about each failure mode individually, which we eventually appreciated. Still, we missed exceptions from time to time.

---

## Where AI gave confident-sounding advice that turned out to be wrong

**`encoding/yaml` doesn't exist in Go's standard library.** Early on, an AI response suggested using `encoding/yaml` for YAML parsing. This package doesn't exist—the standard library has `encoding/json`, `encoding/xml`, etc., but not YAML. The real package is `gopkg.in/yaml.v3`. We caught this before it cost us time, but it's the kind of mistake that could have sent us down a rabbit hole of "why won't this import?"

**AI underestimated Docker capability requirements.** When we asked about nsjail in Docker, the AI initially suggested only `CAP_SYS_ADMIN`. In practice, nsjail needed 12 capabilities and we also needed to disable AppArmor and seccomp profiles. The AI's response was technically correct (SYS_ADMIN is the primary one) but incomplete in a way that would have left us debugging for longer.

**AI suggested `--privileged` for Docker.** Quick and dirty, but `--privileged` grants all capabilities plus device access. It works, but it defeats the purpose of running a security-focused sandbox inside a container. We used it briefly for debugging, then switched to explicit `cap_add` entries. The AI didn't flag the security implications of `--privileged` until we asked specifically.

---

## If we started Phase 1 again tomorrow, what we'd do in the first two days

**Day 1: Docker and nsjail first, not last.** We built the Go service locally, got everything working with direct execution, and then spent Day 7-8 wrestling with Docker. The Docker issues (capabilities, permissions, image size) would have been better to solve on Day 1 when the codebase was small and easy to debug. We'd set up a Dockerfile that can `docker build && docker run && curl /healthz` before writing any business logic.

**Day 1: Write one integration test immediately.** A single test that sends `POST /run` with a Python hello-world and checks the response. This would have caught the nsjail-in-Docker issue on Day 1 instead of Day 7. The investment is 20 minutes; the return is days of confidence.

**Day 2: Implement the error contract fully before touching execution.** We implemented validation and execution interleaved, which meant the error response format changed three times. If we'd locked down the error contract first (all 400 error codes, response shape, test cases), the execution layer would have had a stable target to build against.

**Day 2: Read the spec twice.** We missed the top-level `status` field on first reading and added it later. We missed that `build` should always be present in the response (even for Python, where it's a no-op). Small oversights that cost 30 minutes each to fix. A second careful read of the spec on Day 1 would have caught these.

---

## What we'd keep the same

The layered architecture (API → Runner → Language → Sandbox) was the right call. It made testing easy, made debugging easy, and will make Stage 2 extensions straightforward. The interface-based language registry is ready for YAML without changes to the HTTP layer.

The `defer`-based cleanup pattern saved us from at least three workspace leak bugs that would have been hard to catch in testing.

Starting with `net/http` instead of a framework was correct for Stage 1. Two endpoints don't need routing middleware, context injection, or request binding libraries.

---

## Numbers

- **Time spent:** ~9 working days across 3 weeks
- **Lines of Go:** ~1,200 (excluding tests)
- **Lines of tests:** ~800
- **Lines of docs:** ~2,500
- **Docker image size:** ~300 MiB
- **Unit test runtime:** <500ms
- **Integration test runtime:** ~15s (including Docker startup)
- **AI prompts logged:** 23
- **Hours lost to nsjail-in-Docker:** ~3
