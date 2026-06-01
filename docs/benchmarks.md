# Benchmarks

Stage 1 does not include formal load testing or concurrency benchmarks. This file documents baseline latency measurements from manual testing during development.

Full benchmarks (p50/p95/p99 at 1, 10, 50, 100 concurrent clients) are a Stage 3 deliverable and will be added when bounded concurrency and a load-test script are implemented.

---

## Stage 1 baseline measurements

Measured on a single Docker container (`docker compose up --build`), one request at a time. No concurrent load. Numbers are approximate and vary by host machine.

### Environment

- **Host:** macOS (Apple Silicon / Intel — specify your hardware)
- **Docker:** Docker Desktop for Mac
- **Container:** debian:bookworm-slim runtime image
- **nsjail:** Built from source (tag 3.4)
- **Go:** 1.22

### Endpoint latency

| Endpoint | Payload | HTTP status | Latency |
|----------|---------|-------------|---------|
| `GET /healthz` | — | 200 | <1 ms |
| `POST /run` (py3 hello) | `print("hi")`, 1 test | 200 | 50–200 ms |
| `POST /run` (py3 wrong output) | `print("wrong")`, 1 test | 200 | 50–200 ms |
| `POST /run` (cpp hello) | iostream hello, 1 test | 200 | 200–500 ms |
| `POST /run` (cpp build failure) | syntax error, 1 test | 200 | 100–300 ms |
| `POST /run` (unknown language) | `language: "rust"` | 400 | <1 ms |
| `POST /run` (bad filename) | `source_filename: "../x"` | 400 | <1 ms |

### Where the time goes

For a Python 3 accepted run (single test):
- JSON decode + validation: ~1 ms
- Workspace creation: ~5 ms
- nsjail startup + namespace creation: ~30–100 ms
- Python interpreter startup: ~30–100 ms
- Program execution: <1 ms (for trivial programs)
- Output comparison: <1 ms
- Workspace cleanup: ~5–10 ms

For a C++ accepted run (single test):
- JSON decode + validation: ~1 ms
- Workspace creation: ~5 ms
- Build (nsjail + g++): ~100–300 ms
- nsjail startup for run: ~30–50 ms
- Program execution: <1 ms
- Workspace cleanup: ~5–10 ms

nsjail namespace creation is the dominant cost for short programs. This is expected overhead for per-request sandboxing.

### Validation-only requests

Requests rejected at the validation layer (HTTP 400) return in <1 ms because no workspace is created and no subprocess is spawned. This means validation failures don't consume sandbox resources.

---

## Stage 3 benchmarks (planned)

When bounded concurrency is implemented, this file will include:

1. **Load test tool:** `hey`, `vegeta`, or `k6` script in repo.
2. **Test case:** Trivial Python 3 hello-world (`print("hi")`, one test, expected `"hi\n"`).
3. **Concurrency levels:** 1, 10, 50, 100 concurrent clients.
4. **Metrics per level:**
   - Requests per second
   - p50 latency
   - p95 latency
   - p99 latency
   - Error rate
5. **Environment:** Clean Docker run, specified hardware, no debugger attached.
6. **Sustained load test:** 5-minute continuous run at the concurrency limit, reporting throughput stability and error rate over time.
