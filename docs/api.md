# API

All JSON endpoints use UTF-8 and return `application/json`.

## `GET /healthz` and `GET /readyz`

Both currently return `200` with `{"status":"ok"}` or `{"status":"ready"}`. They are separate so a future readiness check can verify a queue, sandbox binary, or language image without changing the liveness contract.

## `GET /v1/languages`

Returns the supported registry keys.

```json
{"languages":["bash","c","cpp","java","node","python3","verilog"]}
```

## `POST /v1/execute`

Submits source code for a single execution or a set of test cases. The service accepts source files; it never accepts a command string.

```json
{
  "language": "python3",
  "files": [{"name": "main.py", "content": "print(input())"}],
  "stdin": "hello\n",
  "timeout_ms": 2000,
  "memory_limit_mb": 128
}
```

For test evaluation, replace `stdin` with `test_cases`:

```json
{
  "language": "python3",
  "files": [{"name":"main.py","content":"print(2 + 2)"}],
  "test_cases": [{"stdin":"","expected_stdout":"4"}]
}
```

Successful single runs return `stdout`, `stderr`, `exit_code`, `duration_ms`, and `output_truncated`. Test requests return a `tests` array with the same data plus `passed` for each case.

Validation failures return `400`. An occupied execution queue returns `429`. The request body is capped at 300 KiB; source files are capped at 20 files and 256 KiB total; output is capped at 64 KiB. Timeout must be 1–10,000 ms and memory 16–512 MiB.
