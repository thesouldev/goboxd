# Benchmarks

Measured with `hey` against `POST /run` with a Python 3 hello-world request, inside a Docker container running on GitHub Codespaces.

> **Machine**: GitHub Codespaces (2-core, 8 GB RAM)
> **Docker**: 27.x (Codespaces default)
> **Image**: goboxd:dev (Debian bookworm, nsjail 3.4)
> **Date**: 2026-06-01
> **Max concurrent jobs**: 4 (default)

Payload used:

```json
{
  "language": "py3",
  "source": "print('hello, world')",
  "tests": [{"stdin": "", "expected_stdout": "hello, world\n"}]
}
```

Run with: `bash scripts/load_test.sh http://127.0.0.1:8080`

---

## Results

### 1 concurrent client — 50 requests

| Metric | Value |
|--------|-------|
| Requests/sec | 105.6 |
| p50 | 9.4 ms |
| p75 | 10.7 ms |
| p90 | 12.3 ms |
| p95 | 13.4 ms |
| Errors | 0 / 50 |

---

### 10 concurrent clients — 200 requests

| Metric | Value |
|--------|-------|
| Requests/sec | 104.7 |
| p50 | 88.6 ms |
| p75 | 106.4 ms |
| p90 | 122.8 ms |
| p95 | 141.0 ms |
| p99 | 172.3 ms |
| Errors | 0 / 200 |

---

### 50 concurrent clients — 500 requests

| Metric | Value |
|--------|-------|
| Requests/sec | 104.3 |
| p50 | 452.5 ms |
| p75 | 531.2 ms |
| p90 | 567.4 ms |
| p95 | 590.3 ms |
| p99 | 610.6 ms |
| Errors | 0 / 500 |

---

### 100 concurrent clients — 1000 requests

| Metric | Value |
|--------|-------|
| Requests/sec | 103.4 |
| p50 | 916.3 ms |
| p75 | 1045.3 ms |
| p90 | 1203.5 ms |
| p95 | 1233.4 ms |
| p99 | 1303.1 ms |
| Errors | 0 / 1000 |

---

## Analysis

**Throughput is flat across all concurrency levels (~104 req/s)**. This is the expected behaviour of the semaphore-based worker pool: with `GOBOXD_MAX_CONCURRENT_JOBS=4`, the server runs exactly 4 nsjail sandboxes in parallel. Excess requests queue in goroutines rather than being dropped.

**Latency scales linearly with concurrency**, which confirms the queue model:
- 1 client → near-zero queue time → ~9 ms (pure nsjail overhead)
- 10 clients → ~2.5× queue factor → ~89 ms
- 50 clients → ~12.5× queue factor → ~453 ms
- 100 clients → ~25× queue factor → ~916 ms

**Zero errors at every concurrency level.** Every one of the 1,750 requests returned HTTP 200. No request was dropped, timed out at the HTTP layer, or returned a 5xx.

To increase throughput, raise `GOBOXD_MAX_CONCURRENT_JOBS` (limited by host CPU and memory).
