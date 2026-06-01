# API Reference

## Endpoints

### `GET /healthz`

Liveness probe. Returns 200 when the service is running.

**Response:**
```json
{"status": "ok"}
```

---

### `POST /run`

Execute code in a sandbox and return per-test results.

**Request body:**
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

**Field rules:**

| Field | Required | Notes |
|-------|----------|-------|
| `language` | Yes | Must match a configured language ID |
| `source` | Yes | UTF-8, max 256 KiB |
| `source_filename` | No | Single path component, no separators or leading dots |
| `artifact_filename` | No | Same rules as source_filename |
| `build` | No | Override build-step limits and flags |
| `run` | No | Override run-step limits and flags |
| `tests` | No | If empty, a single test with empty stdin/expected is used |
| `build.flags` | No | Must be in the language's allowed_build_flags list |
| `run.flags` | No | Must be in the language's allowed_run_flags list |

**Response (200):**
```json
{
  "build_result": {
    "status": "success",
    "stdout": "",
    "stderr": ""
  },
  "test_results": [
    {
      "status": "pass",
      "stdout": "hi",
      "stderr": "",
      "expected_stdout": "hi"
    }
  ]
}
```

`build_result` is present only for compiled languages.

**Status vocabulary:**

| Status | Meaning |
|--------|---------|
| `pass` | Exit code 0 and stdout matches expected |
| `fail` | Exit code 0 but stdout does not match expected |
| `error` | Non-zero exit code, timeout, or sandbox failure |

For `build_result`:

| Status | Meaning |
|--------|---------|
| `success` | Compilation succeeded (exit code 0) |
| `error` | Compilation failed |

**Error responses:**

| Status Code | Cause |
|-------------|-------|
| 400 | Invalid JSON, missing required fields, unsupported language, invalid filename, disallowed flags |
| 500 | Internal execution failure |

**Output comparison:** Trailing newlines are stripped from both actual and expected stdout before comparison.

**Output truncation:** stdout and stderr are capped at 64 KiB per stream.

---

## Interpreted Language Example (Python)

**Request:**
```json
{
  "language": "python",
  "source": "x = int(input())\nprint(x * 2)",
  "tests": [
    { "stdin": "5\n", "expected_stdout": "10" },
    { "stdin": "0\n", "expected_stdout": "0" }
  ]
}
```

**Response:**
```json
{
  "test_results": [
    { "status": "pass", "stdout": "10\n", "expected_stdout": "10" },
    { "status": "pass", "stdout": "0\n", "expected_stdout": "0" }
  ]
}
```

No `build_result` for interpreted languages.
