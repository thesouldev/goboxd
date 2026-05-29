# Testing Report

## What we asked for

Unit tests that verify the service works.

## What we got

17 test functions covering the executor, handlers, config loading, and readiness probe. All passing.

## Test results

```
PASS  executor    (2.2s)  — 13 tests
PASS  handlers    (0.03s) — 4 tests (10 subtests)
```

## What we tested

### Executor tests (13)

| Test | What it checks | Needs runtime? |
|------|---------------|----------------|
| LoadConfig | YAML loads correctly, 6 languages found | No |
| LoadConfig_InvalidPath | Missing file → error | No |
| LoadConfig_InvalidYAML | Broken YAML → error | No |
| LoadConfig_EmptyLanguages | No languages → error | No |
| PythonHello | `print("hello world")` → correct stdout | python3 |
| BashEcho | `echo "hello bash"` → correct stdout | bash |
| CHello | C compile + run → correct stdout | gcc |
| UnsupportedLanguage | `"brainfuck"` → error | No |
| SyntaxError | Bad Python → non-zero exit + stderr | python3 |
| Timeout | Infinite loop → killed after 2s, exit 124 | python3 |
| CaseInsensitive | `"PYTHON"` works like `"python"` | python3 |
| IsSupported | python=yes, c=yes, brainfuck=no, ""=no | No |
| CheckRuntimes | Returns status for all 6 languages | No |

### Handler tests (4 functions, 10 subtests)

| Test | What it checks |
|------|---------------|
| RunHandler/GET | → 405 |
| RunHandler/empty body | → 400 |
| RunHandler/bad JSON | → 400 |
| RunHandler/missing language | → 400 |
| RunHandler/missing code | → 400 |
| RunHandler/unsupported language | → 400 |
| RunHandler/valid request | → 200 |
| ResponseContentType | Response is `application/json` |
| HealthHandler | → 200 with body "OK" |
| ReadyHandler | → 200 with JSON listing runtimes |

## What we did

- **Tests skip gracefully** — if `gcc` isn't installed, the C test skips instead of failing.
- **Config tests** — we test that bad YAML, missing files, and empty configs all fail with clear errors.
- **Table-driven subtests** — handler tests use Go's `t.Run()` so they're easy to extend.

## What we didn't do

- **No integration tests** — we don't spin up the real Docker container and hit it. Smoke tests were manual (curl).
- **No Node/C++/Java unit tests** — covered by smoke tests, same executor path as Python/C.
- **No load testing** — we don't know how it handles 100 concurrent requests.
- **No mocked executor in handler tests** — the "valid request" handler test actually runs Python.

## How to run

```sh
make test              # all tests (in Docker, all runtimes available)
go test ./...          # on your machine (some tests may skip)
go test -v ./...       # verbose output
```
