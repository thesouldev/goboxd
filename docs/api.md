# API Reference

## POST /run

Runs untrusted source code inside an nsjail sandbox and returns per-test results.

### Request

```json
{
  "language": "cpp",
  "source": "#include <iostream>\nint main(){std::cout<<\"hi\";}",
  "source_filename": "solution.cpp",
  "artifact_filename": "solution",
  "build": {
    "limits": { "wall_time_s": 5, "memory_kb": 1048576, "max_processes": 100 },
    "flags": ["-O2"]
  },
  "run": {
    "limits": { "wall_time_s": 3, "memory_kb": 524288, "max_processes": 64 },
    "flags": []
  },
  "tests": [
    { "stdin": "1\n", "expected_stdout": "hi" }
  ]
}
```

**Field rules**

| Field | Required | Notes |
|-------|----------|-------|
| `language` | Yes | Must match a registered language id. 400 otherwise. |
| `source` | Yes | UTF-8. Max 256 KiB (server-imposed). |
| `source_filename` | Conditional | Required only when `source_filename_strategy: from_request` (e.g. Java). Must be a single path component, no `/`, no `..`, no leading `.`, max 128 chars. |
| `artifact_filename` | Conditional | Same rules as `source_filename`. Required when `artifact_filename_strategy: from_request`. |
| `build.limits` | No | Partial override of language defaults. Can only tighten (lower) limits. |
| `build.flags` | No | Filtered against per-language `flag_allowlist`. 400 if any flag is not allowed. |
| `run.limits` | No | Same as `build.limits`. |
| `run.flags` | No | Same as `build.flags`. |
| `tests` | Yes | At least 1, at most 50. |
| `tests[].stdin` | No | Fed to the program on stdin. |
| `tests[].expected_stdout` | Yes | Compared to the program's stdout. |

### Response (200)

The HTTP status is always 200 once execution completes, regardless of whether user code succeeded.

```json
{
  "status": "wrong_output",
  "build": {
    "status": "ok",
    "stdout": "",
    "stderr": "",
    "duration_ms": 412
  },
  "tests": [
    {
      "status": "wrong_output",
      "stdout": "HI",
      "stderr": "",
      "duration_ms": 38,
      "memory_peak_kb": 8192
    }
  ]
}
```

`build` is omitted for interpreted languages (no build step).

### Status vocabulary

**build.status**

| Value | Meaning |
|-------|---------|
| `ok` | Build succeeded. |
| `failed` | Compiler returned non-zero. |
| `internal_error` | Sandbox setup error (5xx territory at the build level). |

**tests[].status**

| Value | Meaning |
|-------|---------|
| `accepted` | Exact stdout match, zero exit code. |
| `wrong_output` | stdout differs from expected (not just whitespace). |
| `output_whitespace_mismatch` | Differs only in whitespace. |
| `time_exceeded` | Ran past wall_time_s. |
| `memory_exceeded` | Exceeded memory_kb. |
| `runtime_error` | Non-zero exit code (not time/memory). |
| `not_executed` | Build failed before this test ran. |
| `internal_error` | Sandbox setup failed for this test. |

**Top-level status**

`accepted` if and only if `build.status == ok` and every test is `accepted`. Otherwise, the first non-accepted test status. If build failed: `build_failed`.

### Error responses (400)

```json
{
  "error": {
    "code": "invalid_filename",
    "message": "source_filename must be a single path component"
  }
}
```

| code | Trigger |
|------|---------|
| `invalid_json` | Malformed JSON body. |
| `missing_language` | `language` field absent. |
| `unknown_language` | `language` not in registry. |
| `missing_source` | `source` field absent. |
| `source_too_large` | Source exceeds 256 KiB. |
| `body_too_large` | Entire request body too large. |
| `invalid_filename` | Filename fails validation (path traversal, etc.). |
| `missing_source_filename` | Language requires `source_filename` but it was not provided. |
| `missing_artifact_filename` | Language requires `artifact_filename` but it was not provided. |
| `disallowed_flag` | A flag is not on the language's allowlist. |
| `missing_tests` | No tests provided. |
| `too_many_tests` | More than 50 tests. |

5xx is reserved for server failures. Never returned because user code crashed.

---

## GET /healthz

Liveness. No dependencies checked. Returns 200 as long as the process is up.

```json
{ "status": "ok" }
```

---

## GET /readyz

Readiness. Checks nsjail binary + every language's smoke probe.

**200 (all healthy)**
```json
{
  "status": "ok",
  "nsjail": { "ok": true, "version": "nsjail version: 3.4" },
  "languages": {
    "py3":  { "ok": true, "version": "Python 3.11.2" },
    "java": { "ok": true, "version": "javac 17.0.9" }
  }
}
```

**503 (degraded)**
```json
{
  "status": "degraded",
  "nsjail": { "ok": true, "version": "nsjail version: 3.4" },
  "languages": {
    "java": { "ok": false, "error": "javac not found at /usr/bin/javac: ..." }
  }
}
```

---

## GET /info

Always 200. Returns build metadata, nsjail info, the full language list, limits, and live stats.

```json
{
  "build_info": {
    "version": "0.1.0",
    "commit": "abc1234",
    "go_version": "go1.23.0"
  },
  "nsjail": { "path": "/usr/local/bin/nsjail", "version": "nsjail version: 3.4" },
  "languages": [
    {
      "id": "py3",
      "name": "Python 3",
      "version": "Python 3.11.2",
      "default_run_limits": { "wall_time_s": 9, "memory_kb": 102400, "max_processes": 100 }
    }
  ],
  "limits": {
    "max_source_bytes": 262144,
    "max_tests": 50,
    "max_concurrent_jobs": 4
  },
  "stats": {
    "in_flight_jobs": 2,
    "jobs_total": 1042,
    "jobs_failed_internal": 0,
    "last_internal_error_at": null,
    "disk_free_bytes_jail_dir": 53687091200
  }
}
```
