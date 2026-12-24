# API

Requests and responses are JSON. Endpoints under `/v1` require the header `Authorization: Bearer <token>` with the value of `GOBOXD_TOKEN`.

## POST /v1/run

Compiles the source once, if the language has a compile step, and runs it for each test.

```json
{
  "language": "c",
  "source": "#include <stdio.h>\nint main(void) { int n; scanf(\"%d\", &n); printf(\"%d\\n\", n * 2); }",
  "compile": {"args": ["-Wall"], "limits": {"time_ms": 5000}},
  "run": {"limits": {"time_ms": 1000, "memory_mb": 64}},
  "tests": [{"stdin": "21", "expected": "42\n"}]
}
```

| Field | Meaning |
|---|---|
| `language` | ID from `GET /v1/languages` |
| `source` | Program source |
| `source_name` | File name of the source. Required for Java if the public class is not `Main` |
| `files` | Additional files in the working directory, each with `name`, `content` and an optional `encoding` of `text` or `base64` |
| `compile`, `run` | `args` and `limits` for each step. Compile arguments go to the compiler, run arguments go to the program |
| `tests` | 1 to 100 entries with `stdin` and `expected`. Output is not compared if `expected` is omitted |

```json
{
  "status": "ok",
  "compile": {"status": "ok", "exit_code": 0, "stdout": "", "stderr": "", "cpu_ms": 90, "wall_ms": 85, "memory_kb": 18500},
  "tests": [
    {"status": "ok", "match": "exact", "exit_code": 0, "stdout": "42\n", "stderr": "", "cpu_ms": 20, "wall_ms": 20, "memory_kb": 8700}
  ]
}
```

The top-level status is the first status that is not `ok`. All tests run regardless of earlier failures. Tests are skipped after a compile error.

| Status | Meaning |
|---|---|
| `ok` | Exit code 0 and matching output, if compared |
| `wrong_answer` | Exit code 0 and different output |
| `compile_error` | Compilation failed or exceeded a limit; see `compile.status` |
| `runtime_error` | Non-zero exit code or signal |
| `time_limit`, `memory_limit`, `output_limit` | Terminated for exceeding the limit |

`match` is the result of the output comparison, independent of the status: `exact`, `whitespace` when only leading or trailing whitespace differs, or `none`. Invalid UTF-8 in the output is replaced with U+FFFD.

## POST /v1/evaluate

Runs a trusted evaluator script against untrusted files. See [evaluators.md](evaluators.md).

| Field | Meaning |
|---|---|
| `language` | Language of the script; compiled languages are not supported |
| `script` | The evaluator script |
| `evaluator_files` | Files placed in `/evaluator`, not readable by the submission |
| `files` | Submission files, placed in `/work` |
| `args`, `stdin`, `limits` | Passed to the script |

The response has the same fields as `compile` above. The format of `stdout` is defined by the script.

## GET /v1/languages

Returns installed languages, versions, default limits and the server's maximum limits.

## Limits

| Limit | Meaning |
|---|---|
| `time_ms` | CPU time. Wall time is limited to this value plus one second |
| `memory_mb` | Total memory of all processes, including files written to memory |
| `processes` | Maximum number of processes and threads |
| `output_kb` | Maximum size of stdout and stderr, each |

Omitted limits use the language's defaults. Values above the server's maximum are rejected. An additional 32 MB and 100 ms are allocated for sandbox overhead.

## Errors

```json
{"error": {"code": "invalid_request", "field": "run.limits.memory_mb", "message": "run.limits.memory_mb must be between 16 and 2048"}}
```

| HTTP status | Meaning | Retry |
|---|---|---|
| 400 | Invalid request; `field` identifies the location | No |
| 401 | Missing or invalid token | No |
| 411, 413 | Missing `Content-Length`, or body larger than 8 MB | No |
| 500 | Sandbox failure, unrelated to the submitted code | Once |
| 503 | Server at capacity | After `Retry-After` seconds, with jitter |

Closing the connection terminates the request's sandboxes. Retries after client-side timeouts require backoff.

## Unauthenticated endpoints

`GET /healthz` and `GET /readyz` return 200 after all toolchains have been verified. `GET /metrics` is served on port 9090.
