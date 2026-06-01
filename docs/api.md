# goboxd API Specification

## Overview

`goboxd` exposes two HTTP endpoints:

- `GET /healthz` - Liveness check (always responds with HTTP 200)
- `POST /run` - Execute code and return per-test results

All requests and responses are JSON-encoded. Invalid requests return HTTP 400 with error details. Server errors return HTTP 500 with error code `workspace_error` or `internal_error`. User-code failures return HTTP 200 with status information in the response body.

## GET /healthz

Health check endpoint for liveness probes.

### Request

```http
GET /healthz HTTP/1.1
```

### Response

**Status:** HTTP 200

**Body:**

```json
{
  "status": "ok"
}
```

### Notes

- Always responds instantly without checking external tools
- Does not verify compiler or nsjail availability
- Use this for Kubernetes liveness probes

---

## POST /run

Execute source code and return per-test results.

### Request

**Content-Type:** `application/json`

**Body Schema:**

```json
{
  "language": "py3",
  "source": "print(1)",
  "source_filename": "main.py",
  "artifact_filename": "main",
  "build": {
    "flags": ["-O2"],
    "limits": {
      "wall_time_ms": 5000,
      "memory_kb": 1048576,
      "max_processes": 100
    }
  },
  "run": {
    "flags": [],
    "limits": {
      "wall_time_ms": 3000,
      "memory_kb": 262144,
      "max_processes": 64
    }
  },
  "tests": [
    {
      "stdin": "",
      "expected_stdout": "1\n"
    }
  ]
}
```

### Request Fields

#### Top-Level Fields

| Field | Type | Required | Default | Constraints |
|-------|------|----------|---------|-------------|
| `language` | string | Yes | - | Must be `py3` or `cpp` |
| `source` | string | Yes | - | UTF-8 encoded, max 256 KiB |
| `source_filename` | string | No | Language default | Must be valid filename, no path traversal |
| `artifact_filename` | string | No | Language default | For compiled languages, must be valid filename |
| `build` | object | No | - | C++ only; ignored for Python 3 |
| `run` | object | No | - | Optional limit/flag overrides |
| `tests` | array | Yes | - | Array of test objects, min 1, max 50 |

#### `build` and `run` Objects

| Field | Type | Required | Default | Notes |
|-------|------|----------|---------|-------|
| `flags` | array of strings | No | [] | Compiler/runtime flags; validated against allow-list |
| `limits` | object | No | Language defaults | Resource limit overrides |

#### `limits` Object

| Field | Type | Required | Default |
|-------|------|----------|---------|
| `wall_time_ms` | number | No | Language default |
| `memory_kb` | number | No | Language default |
| `max_processes` | number | No | Language default |

#### `tests` Array

Each test object:

| Field | Type | Required | Default | Constraints |
|-------|------|----------|---------|-------------|
| `stdin` | string | No | "" | UTF-8, max 64 KiB |
| `expected_stdout` | string | Yes | - | UTF-8, max 64 KiB |

### Response

**Status:** HTTP 200 (even for user-code failures)

**Body Schema:**

```json
{
  "status": "accepted",
  "build": {
    "status": "ok",
    "stdout": "",
    "stderr": "",
    "duration_ms": 125
  },
  "tests": [
    {
      "status": "accepted",
      "stdout": "1\n",
      "stderr": "",
      "duration_ms": 2,
      "memory_peak_kb": 0
    }
  ]
}
```

### Response Fields

#### Top-Level

| Field | Type | Meaning |
|-------|------|---------|
| `status` | string | Top-level outcome: `accepted`, `build_failed`, `wrong_output`, `output_whitespace_mismatch`, `time_exceeded`, `memory_exceeded`, `runtime_error`, or `internal_error` |
| `build` | object | Build result (always present) |
| `tests` | array | Test results (one per submitted test) |

#### `build` Object

| Field | Type | Meaning |
|-------|------|---------|
| `status` | string | `ok`, `failed`, or `internal_error` |
| `stdout` | string | Captured build stdout (capped at 64 KiB) |
| `stderr` | string | Captured build stderr (capped at 64 KiB) |
| `duration_ms` | number | Build duration in milliseconds |

#### `tests` Array

Each test result object:

| Field | Type | Meaning |
|-------|------|---------|
| `status` | string | Test outcome (see Status Table below) |
| `stdout` | string | Captured program stdout (capped at 64 KiB) |
| `stderr` | string | Captured program stderr (capped at 64 KiB) |
| `duration_ms` | number | Execution duration in milliseconds |
| `memory_peak_kb` | number | Peak memory usage in KB (0 if unmeasured) |

---

## Status Values

### Build Status

| Status | Meaning |
|--------|---------|
| `ok` | Build succeeded or no build was needed (e.g., Python 3) |
| `failed` | Compiler ran and exited with non-zero status |
| `internal_error` | Server failed to run build (e.g., sandbox error) |

### Test Status

| Status | Meaning |
|--------|---------|
| `accepted` | Program exited 0 and stdout matched expected output exactly |
| `wrong_output` | Program exited 0 but stdout did not match |
| `output_whitespace_mismatch` | Program exited 0, stdout matches after trimming whitespace, but not exactly |
| `time_exceeded` | Program exceeded wall-time limit |
| `memory_exceeded` | Program exceeded memory limit |
| `runtime_error` | Program exited with non-zero status |
| `not_executed` | Build failed, so test was skipped |
| `internal_error` | Server failed to run test |

### Top-Level Status

| Status | Condition |
|--------|-----------|
| `accepted` | Build is `ok` and all tests are `accepted` |
| `build_failed` | Build status is `failed` |
| `wrong_output` | First non-accepted test has `wrong_output` |
| `output_whitespace_mismatch` | First non-accepted test has `output_whitespace_mismatch` |
| `time_exceeded` | First non-accepted test has `time_exceeded` |
| `memory_exceeded` | First non-accepted test has `memory_exceeded` |
| `runtime_error` | First non-accepted test has `runtime_error` |
| `internal_error` | Build or any test has `internal_error` |

---

## Error Responses

### HTTP 400 - Bad Request

Returned when the request is invalid before execution starts.

**Schema:**

```json
{
  "error": {
    "code": "unknown_language",
    "message": "language is not registered"
  }
}
```

**Error Codes:**

| Code | Condition |
|------|-----------|
| `bad_json` | Request body is not valid JSON |
| `request_too_large` | Request body exceeds size limit |
| `unknown_language` | Language ID not in registry |
| `language_required` | Language field is missing or empty |
| `source_required` | Source field is missing or empty |
| `source_too_large` | Source exceeds 256 KiB limit |
| `tests_required` | Tests array is missing or empty |
| `too_many_tests` | More than 50 tests submitted |
| `invalid_filename` | Filename fails validation (path traversal, etc.) |
| `disallowed_flag` | Build or run flag is not in allow-list |
| `stdin_too_large` | Test stdin exceeds 64 KiB |
| `expected_stdout_too_large` | Test expected_stdout exceeds 64 KiB |
| `limit_out_of_range` | Requested limit override is invalid |

### HTTP 500 - Server Error

Returned when the server fails during execution.

**Schema:**

```json
{
  "error": {
    "code": "workspace_error",
    "message": "failed to create workspace"
  }
}
```

**Error Codes:**

| Code | Condition |
|------|-----------|
| `workspace_error` | Cannot create, write to, or clean workspace |
| `sandbox_error` | Cannot start nsjail (Stage 1) |
| `internal_error` | Unexpected server failure |

---

## Supported Languages (Stage 1)

### Python 3 (`py3`)

**Display Name:** Python 3

**Type:** Interpreted (no build step)

**Default Filenames:**
- Source: `main.py`
- Artifact: (none)

**Runtime Limits:**
- Wall time: 3 seconds
- Memory: 128 MiB
- Max processes: 64

**Example:**

```json
{
  "language": "py3",
  "source": "print('Hello, World!')",
  "tests": [{"expected_stdout": "Hello, World!\n"}]
}
```

### C++ (`cpp`)

**Display Name:** C++

**Type:** Compiled

**Default Filenames:**
- Source: `main.cpp`
- Artifact: `main`

**Build Command:** `g++ {source} -o {artifact} [flags]`

**Build Limits:**
- Wall time: 5 seconds
- Memory: 1 GiB
- Max processes: 100

**Build Flag Allow-List:**
- `-O0`, `-O1`, `-O2`, `-O3` (optimization levels)
- `-Wall`, `-Wextra` (warnings)
- `-std=c++17`, `-std=c++20` (C++ standards)

**Run Command:** `./{artifact}`

**Runtime Limits:**
- Wall time: 3 seconds
- Memory: 256 MiB
- Max processes: 64

**Example:**

```json
{
  "language": "cpp",
  "source": "#include <iostream>\nint main() { std::cout << \"Hello\" << std::endl; }",
  "build": {"flags": ["-O2", "-Wall"]},
  "tests": [{"expected_stdout": "Hello\n"}]
}
```

---

## Examples

### Python 3 - Accepted

**Request:**

```json
{
  "language": "py3",
  "source": "print(42)",
  "tests": [{"expected_stdout": "42\n"}]
}
```

**Response:**

```json
{
  "status": "accepted",
  "build": {"status": "ok", "stdout": "", "stderr": "", "duration_ms": 0},
  "tests": [{"status": "accepted", "stdout": "42\n", "stderr": "", "duration_ms": 5, "memory_peak_kb": 0}]
}
```

### Python 3 - Wrong Output

**Request:**

```json
{
  "language": "py3",
  "source": "print(40)",
  "tests": [{"expected_stdout": "42\n"}]
}
```

**Response:**

```json
{
  "status": "wrong_output",
  "build": {"status": "ok", "stdout": "", "stderr": "", "duration_ms": 0},
  "tests": [{"status": "wrong_output", "stdout": "40\n", "stderr": "", "duration_ms": 4, "memory_peak_kb": 0}]
}
```

### C++ - Accepted

**Request:**

```json
{
  "language": "cpp",
  "source": "#include <iostream>\nint main() { std::cout << 99 << std::endl; return 0; }",
  "tests": [{"expected_stdout": "99\n"}]
}
```

**Response:**

```json
{
  "status": "accepted",
  "build": {"status": "ok", "stdout": "", "stderr": "", "duration_ms": 150},
  "tests": [{"status": "accepted", "stdout": "99\n", "stderr": "", "duration_ms": 2, "memory_peak_kb": 1024}]
}
```

### C++ - Build Failure

**Request:**

```json
{
  "language": "cpp",
  "source": "#include <iostream>\nint main(){ std::cout << missing semicolon return 0; }",
  "tests": [{"expected_stdout": "output\n"}]
}
```

**Response:**

```json
{
  "status": "build_failed",
  "build": {
    "status": "failed",
    "stdout": "",
    "stderr": "main.cpp:2:44: error: 'missing' does not name a type\n...",
    "duration_ms": 120
  },
  "tests": [{"status": "not_executed", "stdout": "", "stderr": "", "duration_ms": 0, "memory_peak_kb": 0}]
}
```

### Invalid Request - Unknown Language

**Request:**

```json
{
  "language": "rust",
  "source": "fn main() {}",
  "tests": [{"expected_stdout": ""}]
}
```

**Response (HTTP 400):**

```json
{
  "error": {
    "code": "unknown_language",
    "message": "language is not registered"
  }
}
```

---

## Rate Limiting and Quotas (Stage 1)

Stage 1 enforces:

- **Per-request source size limit:** 256 KiB
- **Per-request test count limit:** 50 tests
- **Per-test stdin limit:** 64 KiB
- **Per-test expected output limit:** 64 KiB
- **Output capture limit:** 64 KiB per stream (stdout/stderr)

These limits are enforced before execution starts.

---

## Best Practices

1. **Use stdin for large inputs**: Instead of embedding data in source, pass it via `stdin`
2. **Expect output truncation**: If output exceeds 64 KiB, it will be truncated
3. **Set reasonable expected outputs**: Long exact-match expected outputs can be finicky
4. **Provide clear test names in comments**: In your source code, document what each test does
5. **Use appropriate wall-time limits**: 3 seconds for Python/C++, override if needed
6. **Test locally first**: Use `make run` to test endpoints before integration

---

## Changelog

### Stage 1

- Initial API with `/healthz` and `/run`
- Python 3 and C++ support
- Per-test results with status mapping
- Output truncation and size limits
