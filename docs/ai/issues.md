# Issues Encountered

## Issue 1: Import Cycle

**Symptom**: `go build` failed with "import cycle not allowed" between `internal/api` and `internal/runner`.

**Cause**: `api/handler.go` imported `runner` to call `Run()`. `runner/runner.go` imported `api` for `RunRequest` and `RunResponse` types.

**Resolution**: Extracted shared types (`RunRequest`, `RunResponse`, `TestResult`, etc.) into a new `internal/models/` package. Both `api` and `runner` import `models` without depending on each other.

**Time to fix**: ~5 minutes.

---

## Issue 2: go.sum Checksum Mismatch

**Symptom**: `go mod download` failed with "checksum mismatch" for `gopkg.in/check.v1`.

**Cause**: Manually written `go.sum` file had incorrect hash values.

**Resolution**: Deleted `go.sum` and let `go mod tidy` regenerate it from the module proxy.

**Lesson**: Never manually write `go.sum`. Let the Go toolchain manage it.

---

## Issue 3: Runner Test Compilation Failure

**Symptom**: `go test ./internal/runner/...` failed — `undefined: defaultLimits` and `undefined: models`.

**Cause**: Test file referenced a helper function and import that didn't exist. The test used `defaultLimits()` (which should have been `makeDefaultLimits()`) and forgot to import the models package.

**Resolution**: Added `makeDefaultLimits()` helper function and `models` import to the test file.

**Time to fix**: ~2 minutes.
