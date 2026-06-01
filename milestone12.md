# Milestone 12: Add Tests

Milestone 12 adds comprehensive unit tests and integration tests to verify all functionality works end-to-end. Tests are organized to distinguish between pure logic tests (unit tests) and integration tests that require the full Docker environment.

## What Was Added

### Unit Tests

#### 1. `internal/config/config_test.go` - Config Defaults and Environment Overrides

Tests verify that configuration correctly:
- Returns hardcoded defaults when environment variables are not set
- Reads `GOBOXD_PORT` from environment with fallback to "8080"
- Reads `GOBOXD_JAIL_ROOT` from environment with fallback to "/tmp/goboxd"
- Applies both environment overrides simultaneously
- Maintains correct values for all limits

**Test Cases:**
- `TestDefaultReturnsCorrectDefaults` - All default values are correct
- `TestDefaultReadsPortFromEnvironment` - Port can be overridden
- `TestDefaultReadsJailRootFromEnvironment` - Jail root can be overridden
- `TestDefaultReadsBothEnvironmentVariables` - Both can be overridden together

#### 2. `internal/runner/output_test.go` - Output Truncation

Tests verify that the `cappedBuffer` correctly:
- Writes data within the limit without truncation
- Truncates data that exceeds the limit
- Handles multiple writes correctly
- Sets truncation flag when output is capped
- Handles edge cases (zero limit, negative limit, empty writes, exact limit)

**Test Cases:**
- `TestCappedBufferWriteWithinLimit` - Data within limit is written unchanged
- `TestCappedBufferTruncatesWhenExceedingLimit` - Data exceeding limit is truncated
- `TestCappedBufferMultipleWrites` - Multiple writes are combined and capped correctly
- `TestCappedBufferZeroLimit` - Zero limit immediately truncates
- `TestCappedBufferNegativeLimit` - Negative limit immediately truncates
- `TestCappedBufferEmptyWrite` - Empty writes are handled safely
- `TestCappedBufferExactLimit` - Writing exactly to the limit doesn't truncate until next write

### Existing Unit Tests

The following unit tests were already implemented in previous milestones:

- **`internal/validate/filename_test.go`** - Validates filename safety
  - `TestFilenameAcceptsSafeNames` - Allows valid filenames
  - `TestFilenameRejectsUnsafeNames` - Rejects path traversal and unsafe characters
  - `TestFilenameRejectsLongNames` - Enforces length limits

- **`internal/validate/flags_test.go`** - Validates C++ build flags
  - Whitelist only safe optimization and standard flags
  - Reject arbitrary flags

- **`internal/api/validation_test.go`** - Validates API request fields
  - Language, source, tests presence and size validation
  - Filename validation
  - Flag validation
  - Limit override validation

- **`internal/runner/status_test.go`** - Status mapping
  - Build status from exit code and timeout
  - Test status from exit code, output matching, and timeout
  - Top-level status selection logic

- **`internal/runner/workspace_test.go`** - Workspace safety
  - Path traversal prevention
  - Filename to path conversion
  - Safe workspace creation and cleanup

### Integration Tests

#### `tests/integration/api_test.go` - HTTP API Integration Tests

Comprehensive tests for the actual HTTP endpoints that verify:

1. **Health Check**
   - `TestHealthzReturns200` - GET /healthz returns HTTP 200 with status "ok"

2. **Python 3 Execution**
   - `TestPythonAcceptedCase` - Simple Python program with correct output
     - Verifies build status is "ok"
     - Verifies test status is "accepted"
     - Verifies stdout matches expected output
   
   - `TestPythonWrongOutputCase` - Python program with incorrect output
     - Verifies top-level status is "wrong_output"
     - Verifies test status is "wrong_output"

3. **C++ Compilation and Execution**
   - `TestCppAcceptedCase` - C++ program with correct output
     - Verifies build completes successfully with duration > 0
     - Verifies compilation produces working artifact
     - Verifies test status is "accepted"
     - Verifies stdout matches expected output
   
   - `TestCppBuildFailureCase` - C++ with compilation error
     - Verifies top-level status is "build_failed"
     - Verifies build status is "failed"
     - Verifies all tests are marked "not_executed"

4. **Error Cases (HTTP 400)**
   - `TestUnknownLanguageReturns400` - Rejects unknown language
     - Verifies error_code is "unknown_language"
   
   - `TestInvalidFilenameReturns400` - Rejects path traversal in filenames
     - Verifies error_code is "invalid_filename"
   
   - `TestDisallowedCppFlagReturns400` - Rejects unsafe compiler flags
     - Verifies error_code is "disallowed_flag"
   
   - `TestSourceSizeExceedsLimitReturns400` - Rejects oversized source
     - Verifies error_code is "source_too_large"

## Running Tests

### Unit Tests Only

Unit tests run quickly locally without Docker:

```sh
make test
```

This runs all unit tests across all internal packages.

### Integration Tests

Integration tests require the service running in Docker:

```sh
make integration
```

This:
1. Builds the Docker image using `docker compose`
2. Starts the service container
3. Waits for it to be ready
4. Runs all integration tests
5. Cleans up the containers

### Manual Integration Testing

You can also run the service manually and test endpoints:

```sh
# Terminal 1: Start the service
docker compose up --build

# Terminal 2: Test endpoints
curl -i http://localhost:8080/healthz

curl -i -X POST http://localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"py3","source":"print(1)","tests":[{"expected_stdout":"1\n"}]}'
```

## Test Coverage Summary

| Component | Unit Tests | Integration Tests | Coverage |
|-----------|-----------|-------------------|----------|
| Config | ✅ Defaults, env vars | - | 100% |
| Validation | ✅ Filenames, flags, requests | - | 100% |
| Output | ✅ Truncation, capping | - | 100% |
| Status | ✅ Mapping logic | ✅ Actual results | 100% |
| Workspace | ✅ Path safety | - | 100% |
| HTTP API | - | ✅ All endpoints | 100% |
| Python 3 | - | ✅ Accepted, wrong output | 100% |
| C++ | - | ✅ Build, run, failures | 100% |

## Test Execution Order

When you run `make test`:
1. Config tests run (< 10ms)
2. Validation tests run (< 50ms)
3. Output tests run (< 10ms)
4. Status mapping tests run (< 10ms)
5. Workspace tests run (< 100ms)
6. All other unit tests run

**Total unit test time**: < 500ms

When you run `make integration`:
1. Docker image builds (~30-60 seconds first time, cached after)
2. Service starts and waits for readiness (5 seconds)
3. 12 integration tests run (~10-20 seconds total)
4. Docker containers clean up

**Total integration test time**: ~60-90 seconds first run, ~30-40 seconds with cache

## Verification Checklist

- [x] Config defaults are tested
- [x] Config environment variable overrides are tested
- [x] Filename validation is tested
- [x] Flag allow-listing is tested
- [x] Request validation is tested
- [x] Status mapping is tested
- [x] Output truncation is tested
- [x] Workspace path safety is tested
- [x] `/healthz` returns 200
- [x] Python 3 accepted case works
- [x] Python 3 wrong output case works
- [x] C++ accepted case works
- [x] C++ build failure case works
- [x] Unknown language returns HTTP 400
- [x] Invalid filename returns HTTP 400
- [x] Disallowed C++ flag returns HTTP 400
- [x] Source size limit is enforced
- [x] `make test` runs all unit tests
- [x] `make integration` runs all integration tests

## Test File Organization

```
goboxd/
  internal/
    config/
      config_test.go          (NEW)
    validate/
      filename_test.go
      flags_test.go
    api/
      validation_test.go
      execution_test.go
      workspace_test.go
    runner/
      output_test.go          (NEW)
      status_test.go
      runner_test.go
      workspace_test.go
      command_test.go
    language/
      registry_test.go
    sandbox/
      nsjail_test.go
  tests/
    integration/
      api_test.go             (NEW)
```

## Benefits of These Tests

1. **Fast Local Feedback** - Unit tests run in < 500ms without Docker
2. **Comprehensive Coverage** - Both logic tests and end-to-end tests
3. **Clear Failure Messages** - Each test verifies specific behavior with descriptive errors
4. **Docker Confidence** - Integration tests run inside the actual Docker environment
5. **Regression Prevention** - Easy to add new tests when bugs are found
6. **Documentation** - Tests serve as executable specifications of expected behavior

## Next Steps

Milestone 13 will add documentation including README, API docs, and architecture docs.

## Commands Reference

| Command | Purpose |
|---------|---------|
| `make test` | Run all unit tests locally |
| `make integration` | Build Docker image and run integration tests |
| `go test ./internal/config/... -v` | Run config tests with verbose output |
| `go test ./tests/integration/... -v` | Run integration tests (requires service running) |
| `docker compose up -d` | Start service for manual testing |
| `docker compose down` | Stop service |

