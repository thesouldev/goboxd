# API Documentation

The `goboxd` platform provides a lightweight REST API for submitting code execution jobs and retrieving telemetry.

## Base URL
All API requests should be made to `http://localhost:8080`.

---

## 1. Submit Code for Execution
Submit a new code execution job to the async worker queue.

* **Endpoint**: `POST /run`
* **Content-Type**: `application/json`

### Request Schema
| Field | Type | Description | Required |
| :--- | :--- | :--- | :--- |
| `language` | string | The target runtime (e.g., `py3`, `node`, `cpp`) | Yes |
| `source` | string | The raw source code to execute | Yes |
| `tests` | array | List of test case objects | Yes |
| `tests[].stdin` | string | Standard input for the test case | No |
| `tests[].expected_stdout` | string | The expected standard output | Yes |

**Sample Request**:
```json
{
  "language": "cpp",
  "source": "#include <iostream>\nusing namespace std;\nint main() {\n    int a, b;\n    if (cin >> a >> b) cout << (a + b) << endl;\n    return 0;\n}",
  "tests": [
    {
      "stdin": "5 10",
      "expected_stdout": "15"
    }
  ]
}
```

**Response**:
```json
{
  "status": "queued",
  "job_id": "fbc66f5d-7a6c-4860-96f3-f9331828f731"
}
```

---

## 2. Retrieve Job Result
Fetch the execution result and test case outcomes of a submitted job.

* **Endpoint**: `GET /jobs/{id}`

### Response Schema
Returns a complete `JobResult` object including the overall outcome and individual test case execution details.

**Sample Response**:
```json
{
  "id": "fbc66f5d-7a6c-4860-96f3-f9331828f731",
  "status": "accepted",
  "passed": true,
  "stdout": "15\n",
  "stderr": "",
  "exit_code": 0,
  "error": "",
  "result": {
    "stdout": "15\n",
    "stderr": "",
    "exit_code": 0,
    "error": "",
    "time_ms": 112
  },
  "test_cases": [
    {
      "test_index": 0,
      "passed": true,
      "status": "accepted",
      "expected": "15",
      "actual": "15",
      "stderr": "",
      "error": "",
      "exit_code": 0,
      "time_ms": 112
    }
  ]
}
```

---

## 3. Metrics Telemetry
Retrieve internal Prometheus-compatible metrics.

* **Endpoint**: `GET /metrics`

**Sample Output**:
```text
# HELP goboxd_jobs_total Total number of jobs processed.
# TYPE goboxd_jobs_total counter
goboxd_jobs_total 42

# HELP goboxd_active_workers Number of active worker goroutines.
# TYPE goboxd_active_workers gauge
goboxd_active_workers 1
```

---

## 4. Health Check
Simple endpoint for liveness probes.

* **Endpoint**: `GET /healthz`

**Response**:
```json
{
  "status": "ok"
}
```
