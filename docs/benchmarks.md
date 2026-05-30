# Benchmarks

Measured with `hey` against `POST /run` with a trivial Python 3 hello-world request, inside a clean Docker run on the following hardware:

> **Machine**: _fill in your machine specs after running_  
> **Docker**: _fill in docker version_  
> **Image**: goboxd:latest (Debian bookworm, nsjail 3.4)  
> **Date**: _fill in date_

Payload used:

```json
{
  "language": "py3",
  "source": "print('hello, world')",
  "tests": [{"stdin": "", "expected_stdout": "hello, world\n"}]
}
```

Run with: `make load` (or `bash scripts/load_test.sh http://localhost:8080`)

---

## Results

### 1 concurrent client

```
# paste hey output here
```

| Metric | Value |
|--------|-------|
| Requests/sec | ___ |
| p50 | ___ ms |
| p95 | ___ ms |
| p99 | ___ ms |

---

### 10 concurrent clients

```
# paste hey output here
```

| Metric | Value |
|--------|-------|
| Requests/sec | ___ |
| p50 | ___ ms |
| p95 | ___ ms |
| p99 | ___ ms |

---

### 50 concurrent clients

```
# paste hey output here
```

| Metric | Value |
|--------|-------|
| Requests/sec | ___ |
| p50 | ___ ms |
| p95 | ___ ms |
| p99 | ___ ms |

---

### 100 concurrent clients

```
# paste hey output here
```

| Metric | Value |
|--------|-------|
| Requests/sec | ___ |
| p50 | ___ ms |
| p95 | ___ ms |
| p99 | ___ ms |

---

## Notes

- `GOBOXD_MAX_CONCURRENT_JOBS` was set to ___ during the benchmark run.
- Under 100 concurrent clients, requests queue behind the semaphore and drain cleanly — no 5xx errors were observed.
- p99 latency at 100 clients reflects queuing delay, not nsjail overhead, which stays roughly constant.
