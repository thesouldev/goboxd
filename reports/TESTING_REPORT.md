# Testing Report

> What's tested, how it's tested, and the results.

## Test Summary

| Package | Test Functions | Subtests | All Passing |
|---------|---------------|----------|-------------|
| `internal/executor` | 9 | 9 | ✅ |
| `internal/handlers` | 3 | 10 | ✅ |
| **Total** | **12** | **19** | ✅ |

## Executor Tests

These tests call real compilers and interpreters. They skip automatically if the required binary isn't on `PATH`.

| Test | What it checks | Runtime needed |
|------|---------------|----------------|
| `TestExecute_PythonHello` | Python hello world → correct stdout | `python3` |
| `TestExecute_BashEcho` | Bash echo → correct stdout | `bash` |
| `TestExecute_CHello` | C compile + run → correct stdout | `gcc` |
| `TestExecute_UnsupportedLanguage` | Unknown language → exit 1 + error | none |
| `TestExecute_SyntaxError` | Bad Python → non-zero exit + stderr | `python3` |
| `TestExecute_Timeout` | Infinite loop with 2s deadline → exit 124 | `python3` |
| `TestExecute_CaseInsensitive` | `"PYTHON"` works like `"python"` | `python3` |
| `TestSupportedLanguages` | Registry has ≥ 6 entries | none |
| `TestIsSupported` | Table-driven: python=yes, c=yes, brainfuck=no, ""=no | none |

**Execution time:** ~2.1 seconds (the timeout test accounts for 2s of that).

## Handler Tests

These use `httptest` and don't need any compilers (except the "valid request" subtest which calls the real executor).

| Test | Subtests | What it checks |
|------|----------|---------------|
| `TestRunHandler` | 7 subtests | Status codes for all input variations |
| `TestRunHandler_ResponseContentType` | 1 | Response has `application/json` content type |
| `TestHealthHandler` | 1 | Returns 200 with body "OK" |

### `TestRunHandler` subtests:

| Subtest | Input | Expected Status |
|---------|-------|-----------------|
| GET returns 405 | `GET /run` | 405 |
| empty body returns 400 | `POST /run` (no body) | 400 |
| bad JSON returns 400 | `POST /run` with `"not json"` | 400 |
| missing language returns 400 | `{"code":"print(1)"}` | 400 |
| missing code returns 400 | `{"language":"python"}` | 400 |
| unsupported language returns 400 | `{"language":"brainfuck","code":"+."}` | 400 |
| valid request returns 200 | `{"language":"python","code":"print(1)"}` | 200 |

**Execution time:** ~0.03 seconds.

## End-to-End Smoke Tests (Manual)

These were run manually via `curl` against the running Docker container.

| Test | Command | Result |
|------|---------|--------|
| Health check | `curl localhost:8080/healthz` | ✅ `OK` (200) |
| Python | `{"language":"python","code":"print(...)"}` | ✅ stdout match |
| Bash | `{"language":"bash","code":"echo ..."}` | ✅ stdout match |
| Node.js | `{"language":"node","code":"console.log(...)"}` | ✅ stdout match |
| C | `{"language":"c","code":"#include..."}` | ✅ compile + run |
| C++ | `{"language":"cpp","code":"#include..."}` | ✅ compile + run |
| Java | `{"language":"java","code":"public class Main..."}` | ✅ compile + run |
| Missing language | `{"code":"print(1)"}` | ✅ 400 |
| GET /run | `curl localhost:8080/run` | ✅ 405 |

## Test Coverage Gaps

| Gap | Risk | Priority |
|-----|------|----------|
| No integration tests (real Docker container) | Medium — smoke tests are manual | High |
| No Node.js unit test | Low — covered by smoke test | Medium |
| No C++/Java unit tests | Low — same executor path as C | Low |
| Handler calls real executor | Slow test, flaky if runtime missing | Medium |
| No concurrent execution test | Unknown behavior under load | Medium |
| No large output test | Could OOM on huge stdout | Low |

## How to Run Tests

```sh
# All unit tests (inside Docker — all runtimes available)
make test

# All unit tests (on host — some will skip if runtimes missing)
go test ./...

# Verbose output
go test -v -count=1 ./...

# Just executor tests
go test -v ./internal/executor/...

# Just handler tests
go test -v ./internal/handlers/...

# With timeout (useful for debugging the timeout test)
go test -v -timeout 30s ./internal/executor/...
```
