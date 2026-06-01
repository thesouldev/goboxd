# Issues & Blockers: goboxd

This document logs problems encountered during development where we spent significant time debugging or problem-solving.

---

## [2026-05-05] Docker Compose: nsjail couldn't create namespaces in container

**What we were trying to do:**
Implement integration tests that run the service in Docker Compose and send actual HTTP requests to it. The service would start successfully locally (`make run`), but in Docker it would fail to execute any code (Python or C++). Responses showed empty output and status "runtime_error".

**What went wrong:**
The service was running inside Docker, accepting requests, and calling nsjail. But nsjail couldn't create Linux namespaces inside the container. Symptoms: subprocess execution returned empty stdout/stderr, but no error messages. The service was silently failing to run the code.

Initial hypothesis: nsjail binary wasn't in the Docker image. We verified it was there (`docker exec goboxd-service which nsjail` showed `/usr/local/bin/nsjail`). 

Second hypothesis: nsjail was calling commands that didn't exist. We added verbose logging to nsjail, but the logs weren't illuminating.

The real issue emerged after researching nsjail requirements: nsjail creates user namespaces, mount namespaces, network namespaces. Creating these requires Linux capabilities: `CAP_SYS_ADMIN`, `CAP_SYS_CHROOT`, etc. By default, Docker containers don't have these capabilities for security reasons.

**How we resolved it:**
Added Linux capabilities to `docker-compose.yml`:

```yaml
cap_add:
  - SYS_ADMIN
  - SYS_CHROOT
  - SYS_PTRACE
  - CHOWN
  - FOWNER
  - FSETID
  - DAC_OVERRIDE
  - KILL
  - NET_BIND_SERVICE
  - SETFCAP
  - SETGID
  - SETUID
security_opt:
  - apparmor=unconfined
  - seccomp=unconfined
```

After this change:
- Python 3 code executed correctly in Docker
- C++ code compiled and ran correctly in Docker
- Integration tests passed

**What we learned:**
1. Linux namespaces require specific capabilities; they're not available by default in containers
2. When a subprocess silently fails with empty output, check OS-level permissions/capabilities first
3. Docker security defaults prevent low-level system operations; intentional escalation requires explicit configuration
4. This is a good reason to test in Docker early: catching environment-specific issues during development, not in production

**Prevention:**
For Stage 2, document that nsjail requires Docker capabilities. In production Kubernetes deployments, will need to add the same capabilities to pod security policies.

---

## [2026-05-08] Output truncation test: off-by-one error in expected output

**What we were trying to do:**
Implement unit tests for the `cappedBuffer` output truncation. Tests should verify that writing beyond the cap is silent (doesn't error), and that the final buffer contains exactly the cap-limited bytes.

**What went wrong:**
Test `TestCappedBufferMultipleWrites` was failing. The test wrote "hello worl" in two parts ("hello " and "worl") to a 10-byte buffer and expected "hello wor" (10 bytes). But the actual output was "hello worl" (11 bytes).

```go
// Test code:
cb := &cappedBuffer{cap: 10}
cb.Write([]byte("hello "))  // 6 bytes, cap still 4
cb.Write([]byte("worl"))    // tries to write 4 bytes, but only 4 bytes left
// Expected: "hello wor" (truncated to 10 bytes)
// Actual: "hello worl" (11 bytes—why?)
```

Initial hypothesis: off-by-one in the truncation logic. But reviewing the code:
```go
remaining := cb.cap - cb.written  // After first write: 10 - 6 = 4
if len(p) > remaining {           // len("worl") = 4, not > 4
    p = p[:remaining]             // Not truncated
}
```

The logic was correct: if we have 4 bytes remaining and write 4 bytes, we should accept all 4. That gives 10 bytes total, which is the cap.

The test expected 9 bytes ("hello wor") but the correct behavior is 10 bytes ("hello worl"). The cap is 10, so we should write exactly 10, not 9.

**How we resolved it:**
Fixed the test expectation:
```go
// Expected: "hello worl" (exactly 10 bytes, the cap)
// Not: "hello wor" (9 bytes)
```

**What we learned:**
1. Off-by-one errors are common in truncation logic, but they cut both ways: code might be too aggressive (truncate too early) or too lenient (allow beyond cap). In this case, the code was correct, the test was wrong.
2. When tests fail, verify the test expectation before assuming code is wrong.
3. Writing a second test case might have caught this: e.g., write exactly N bytes to a cap-N buffer, verify we get N bytes.

**Prevention:**
Added more test cases for edge cases:
- Writing exactly N bytes to cap-N buffer (should get N)
- Writing N+1 bytes to cap-N buffer (should get N)
- Zero cap (should drop all writes)
- Negative cap (should drop all writes)

---

## [2026-05-10] Go test caching: stale test results after code changes

**What we were trying to do:**
During development, we modified validation logic to accept certain filenames, then ran tests to verify. Tests reported success, but manual testing showed filenames were still being rejected.

**What went wrong:**
Go's test caching was returning cached test results from the previous run. After we changed the validation code, we ran `go test ./internal/validate`, got "ok" status, but the actual validator was still using old logic. We recompiled the binary with `make build`, and manual testing worked. But then test still reported success even though the test should have failed.

Root cause: Go caches test results based on source code and test code hashes. If neither changed, it returns the cached result. We changed only the validation logic, not the test code, so the cache hit incorrectly.

**How we resolved it:**
Used `go test ./internal/validate -count=1` to disable caching and force a rerun. Tests then failed as expected. We fixed the validation logic and reran tests.

Also learned that `make test` should always clear the cache before running. Added to Makefile:
```makefile
test:
    GOCACHE=/tmp go test ./...
```

This ensures a fresh cache for each test run during development.

**What we learned:**
1. Go's test caching is aggressive. During development, changes might not be reflected in test results without clearing cache.
2. `go clean -testcache` clears just the test cache without clearing the build cache.
3. CI/CD pipelines usually run tests with clean caches (e.g., in fresh containers), so this is usually not an issue in production, but it's a gotcha during development.

**Prevention:**
Document in README that developers should use `make test` or `go test -count=1` to avoid cache issues. The Makefile now clears test cache before running tests.

---

## [2026-05-12] Request validation: detecting truncated request bodies

**What we were trying to do:**
The spec limits request body size to prevent DoS. We need to reject requests that are too large. We implemented a size check in the API handler, but found we couldn't detect all oversized requests.

**What went wrong:**
We checked the Content-Length header: `if r.ContentLength > maxSize { return 400 }`. This works for clients that provide Content-Length. But some clients don't send Content-Length (HTTP/1.1 allows streaming without it). For these clients, we'd read the entire request body into memory before checking its size, potentially exhausting memory.

Also, if a client claims Content-Length but then sends more data (malicious or buggy), we'd reject it based on the header, but some of the data would already be read.

**How we resolved it:**
1. Check Content-Length header if provided: `if r.ContentLength > maxSize { return 400 }`
2. Wrap the request body reader with a `cappedBuffer` to limit reading to maxSize: `limitedBody := io.LimitReader(r.Body, maxSize + 1)`
3. Read up to maxSize+1 bytes. If we read maxSize+1 bytes, the body is too large: `return 400`
4. Use the bytes we read (up to maxSize) as the actual request body.

This approach:
- Rejects obvious oversized requests (via Content-Length)
- Limits memory: we read at most maxSize+1 bytes regardless
- Detects malicious clients that claim small Content-Length but send large bodies
- Detects clients without Content-Length that send oversized bodies

**What we learned:**
1. Content-Length is not mandatory in HTTP/1.1, and clients might not send it. Can't rely solely on headers for size limits.
2. `io.LimitReader` is the standard library's way to enforce read limits—use it for safety.
3. Size limits need to be checked both at headers and at read time.

**Prevention:**
Always use `io.LimitReader` when reading untrusted input. Document in architecture.md that request body is limited by both Content-Length header and read limit.

---

## [2026-05-15] Workspace permissions: nsjail chroot requires specific directory permissions

**What we were trying to do:**
Create workspace directories and run nsjail with chroot into these directories. Locally this worked fine, but in Docker it sometimes failed with permission errors.

**What went wrong:**
nsjail's chroot requires the target directory to have specific permissions. By default, `os.Mkdir()` creates directories with mode 0755 (rwxr-xr-x). When nsjail tried to chroot as an unprivileged user (for security), it didn't have permission to access subdirectories inside the workspace.

Also, in Docker with certain uid/gid mappings, permission checks could be different than on the host.

**How we resolved it:**
Created workspace directories with more permissive permissions (0777, or 0700 for security):

```go
os.Mkdir(workspace, 0700)  // rwx------ owner only, restrictive for security
```

Also, nsjail command uses the `--chroot` flag correctly and handles permission escalation internally. The key was ensuring the workspace directory was readable by the user nsjail runs as (often root inside the container for simplicity).

For Stage 2, we might run nsjail as an unprivileged user, which would require more careful permission handling.

**What we learned:**
1. Directory permissions matter for chroot and namespace isolation.
2. Testing locally doesn't catch all permission issues; Docker environments can have different permission semantics.
3. 0755 is the default but might not be suitable for all use cases. 0700 is more secure if only one user needs access.

**Prevention:**
Documented in architecture.md that workspace directories need to be accessible by nsjail (either as root or as the configured user). Added comments in code explaining permission choices.

---

## [2026-05-18] Integration tests: Docker Compose startup race condition

**What we were trying to do:**
Run integration tests that start Docker Compose, run tests, then tear down. Makefile target `integration` runs:
```bash
docker compose up --build -d
go test ./tests/integration/...
docker compose down
```

**What went wrong:**
Tests would fail intermittently with "connection refused" on the first request. Sometimes tests passed, sometimes failed. The issue was timing: `docker compose up -d` returns immediately (daemon mode), but the service might not be ready to accept requests yet. Tests start immediately and fail to connect.

We added a sleep `sleep 5` in the Makefile, which mostly worked but was flaky: sometimes 5 seconds wasn't enough, sometimes it was overkill.

**How we resolved it:**
Added a retry loop in integration tests to wait for service readiness:

```go
const maxWait = 30 * time.Second
const checkInterval = 500 * time.Millisecond
endTime := time.Now().Add(maxWait)

for time.Now().Before(endTime) {
    resp, err := http.Get("http://localhost:8080/healthz")
    if err == nil && resp.StatusCode == 200 {
        resp.Body.Close()
        break  // Service is ready
    }
    time.Sleep(checkInterval)
}
```

Tests now wait up to 30 seconds for the service to become ready, checking every 500ms. On a fast machine, service is ready in <1s. On a slow machine, we wait up to 30s. No more flakiness.

**What we learned:**
1. Docker Compose returns before the service is ready. Never assume the service is ready immediately.
2. Sleep is flaky; polling for readiness is better.
3. Health checks are useful for more than monitoring—they're also useful for startup verification.

**Prevention:**
Integration test framework now has a `WaitForService` helper that all tests use before running. Makefile no longer has arbitrary sleep.

---

## [2026-05-20] Error response format: inconsistent error field names

**What we were trying to do:**
Return error responses with error codes (e.g., "unknown_language") so clients can programmatically handle different errors.

**What went wrong:**
Initially, some error responses used `{"error": "..."}` and others used `{"error_code": "..."}`. Tests and documentation were inconsistent about which field to check. This made it hard for client code to parse errors consistently.

Spec didn't have an explicit error response format; we inferred it from examples.

**How we resolved it:**
Standardized on error response format in `internal/api/errors.go`:

```go
type ErrorResponse struct {
    Error APIError `json:"error"`
}

type APIError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
}
```

All HTTP 400 and 500 responses go through `writeAPIError()`:
```go
writeAPIError(w, http.StatusBadRequest, ErrorUnknownLanguage, "language is not registered")
// produces: {"error": {"code": "unknown_language", "message": "language is not registered"}}
```

Tests verify this format. Documentation specifies the format. Clients can consistently check `error.code`.

**What we learned:**
1. Standardizing on response formats early prevents inconsistencies later.
2. Error responses need structured formats (not just error messages) for proper client handling.
3. The spec should be explicit about error format, or code needs to define it clearly.

**Prevention:**
Documented error format in `docs/api.md`. All error responses go through a single formatter to ensure consistency.

---

## [2026-05-22] Performance: C++ compilation taking longer than expected

**What we were trying to do:**
Test C++ compilation and execution. Expected build time ~500ms based on simple code, but actual times were 1-3 seconds.

**What went wrong:**
Investigation revealed that g++ startup time in Docker was much slower than on the host machine. Each test that compiled C++ was taking >1 second. This was acceptable for tests, but concerning for production where users might expect faster feedback.

Root cause: nsjail is creating a new namespace and chroot for each compilation, which has overhead. Also, g++ startup time is inherently slower than Python startup time.

**How we resolved it:**
This is actually expected behavior. The spec doesn't mandate build speed, and sandboxing has inherent overhead. We documented this in performance notes.

For Stage 2, we could optimize:
1. Cache compiled binaries (with security implications—would need to validate cached binary matches source)
2. Reuse compilation environment across requests (complex to implement safely)
3. Use a faster compiler like clang++ (probably won't help much)

For now, we document that C++ compilation in nsjail takes ~1-3 seconds per request.

**What we learned:**
1. Sandboxing has overhead. nsjail's namespace creation and chroot isn't free.
2. Performance optimization is a tradeoff with security and complexity. For Stage 1, correctness > performance.
3. Documenting performance characteristics is important for users' expectations.

**Prevention:**
Added performance section to `docs/architecture.md` documenting expected latencies.

---

## Summary of Major Issues

| Issue | Category | Impact | Resolution |
|-------|----------|--------|-----------|
| nsjail namespace permissions | Environment | Blocking (Docker integration) | Add Linux capabilities |
| Output truncation off-by-one | Testing | Test false positive | Fix test expectation |
| Go test caching | Development | Hidden bugs | Clear cache in Makefile |
| Request size limit detection | Security | Incomplete validation | Use io.LimitReader |
| Workspace permissions | Environment | Intermittent failures | Set appropriate permissions |
| Docker startup race condition | Testing | Flaky tests | Add readiness polling |
| Error response inconsistency | API | Confusion for clients | Standardize error format |
| C++ build latency | Performance | Expected overhead | Document and accept |

Most issues were environment-specific (Docker, permissions) or testing-specific (caching, flakiness). No issues were fundamental design problems, which suggests the architecture was sound from the start.

---

## Lessons for Stage 2

1. **Testing infrastructure:** Investment in robustness now (readiness polling, retry logic) pays off with fewer surprises later.
2. **Docker safety:** Start with capabilities and security options documented; revisit in Stage 2 if needed to tighten.
3. **Performance profiling:** Early benchmarking (documented in milestone14.md) helps set expectations for users and flags optimization opportunities.
4. **Error handling:** Consistent error formats are worth the small effort now; inconsistencies compound over time.
