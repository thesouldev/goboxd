# API Documentation

## POST /run

Execute source code in a sandboxed environment and compare output against test cases.

### Request

```json
{
  "language": "py3",
  "source": "print(input())",
  "source_filename": "solution.py",
  "artifact_filename": "solution",
  "build": {
    "limits": { "wall_time_s": 30, "memory_kb": 1048576, "max_processes": 100 },
    "flags": ["-O2", "-Wall"]
  },
  "run": {
    "limits": { "wall_time_s": 3, "memory_kb": 524288, "max_processes": 64 }
  },
  "tests": [
    { "stdin": "hello", "expected_stdout": "hello\n" }
  ]
}
```

### Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| language | string | Yes | Language ID from config |
| source | string | Yes | UTF-8 source code, max 256 KiB |
| source_filename | string | No | Required for languages with `from_request` strategy |
| artifact_filename | string | No | Required for languages with `from_request` strategy |
| build | object | No | Build step overrides |
| run | object | No | Run step overrides |
| tests | array | Yes | At least 1, max 50 test cases |

### Response 200

```json
{
  "status": "accepted",
  "build": {
    "status": "ok",
    "stdout": "",
    "stderr": "",
    "duration_ms": 412
  },
  "tests": [
    {
      "status": "accepted",
      "stdout": "hello\n",
      "stderr": "",
      "duration_ms": 30,
      "memory_peak_kb": 8192
    }
  ]
}
```

### Top-level status rules

- `accepted`: build ok AND all tests accepted
- `build_failed`: build status != ok (all tests become `not_executed`)
- Otherwise: first non-accepted test status

### Test statuses

- `accepted` — output matches expected
- `wrong_output` — output differs
- `output_whitespace_mismatch` — differs only in leading/trailing whitespace
- `time_exceeded` — wall time limit hit
- `memory_exceeded` — memory limit hit
- `runtime_error` — non-zero exit code
- `not_executed` — skipped (build failed)
- `internal_error` — sandbox failure

### Error Response 400

```json
{
  "error": {
    "code": "invalid_filename",
    "message": "filename contains path separator"
  }
}
```

Error codes: `invalid_json`, `unknown_language`, `missing_field`, `body_too_large`, `source_too_large`, `too_many_tests`, `invalid_filename`, `disallowed_flag`, `test_stdin_too_large`, `test_expected_too_large`.

## GET /healthz

Liveness probe. Always returns 200.

```json
{"status": "ok"}
```

## GET /readyz

Readiness probe. Returns 200 if all dependencies are available, 503 otherwise.

```json
{
  "status": "ok",
  "nsjail": { "ok": true, "version": "3.4" },
  "languages": {
    "py3": { "ok": true, "version": "Python 3.11.2" },
    "java": { "ok": false, "error": "javac not found at /usr/bin/javac" }
  }
}
```

## GET /info

System information and runtime stats.

```json
{
  "build_info": { "version": "0.1.0", "commit": "abc123", "go_version": "go1.22.0" },
  "nsjail": { "path": "/usr/bin/nsjail", "version": "3.4" },
  "languages": [...],
  "limits": { "max_source_bytes": 262144, "max_tests": 50, "max_concurrent_jobs": 16 },
  "stats": {
    "in_flight_jobs": 3,
    "jobs_total": 41892,
    "jobs_failed_internal": 4,
    "last_internal_error_at": "2026-06-01T12:00:00Z",
    "disk_free_bytes_jail_dir": 53687091200
  }
}
```
