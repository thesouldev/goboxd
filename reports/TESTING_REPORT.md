# Testing Report

## What I needed

Unit tests that prove the service actually works.

## What I wrote

17 test functions covering the executor, handlers, config loading, and readiness probe. All passing.

## Results

```
PASS  executor    (2.2s)  — 13 tests
PASS  handlers    (0.03s) — 4 tests (10 subtests)
```

## What I tested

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

## What I did

- **Made tests skip gracefully** — if `gcc` isn't installed, the C test skips instead of failing. This way the test suite works both inside Docker (all runtimes) and on a bare machine.
- **Tested config edge cases** — bad YAML, missing files, empty configs all fail with clear errors.
- **Used table-driven subtests** — the handler tests use `t.Run()` so adding a new test case is just adding a row. AI suggested this pattern and I liked how clean it made the code.

## What I didn't test

- **No integration tests** — I tested the real endpoints manually with curl, but there's no automated test that spins up the Docker container.
- **No Node/C++/Java unit tests** — they use the same executor path as Python/C, so I covered them with smoke tests.
- **No load testing** — don't know how it handles concurrent requests yet.
- **Handler tests call real runtimes** — the "valid request" test actually runs Python. Should use a mock. I'll fix that later.

## How to run

```sh
make test              # all tests (in Docker)
go test ./...          # on your machine (some may skip)
go test -v ./...       # verbose
```
