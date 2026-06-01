# Design Patterns: goboxd

This document records patterns and idioms discovered during development that are specific enough to be reusable.

---

## Deferred cleanup with error capture

**Context:**
A function needs to clean up a resource (delete a temp directory, close a file) on every exit path, including early returns on error. But cleanup might also fail, and we need to ensure that the original error doesn't get shadowed by the cleanup error.

**Pattern:**
Use a named return value and a deferred function that checks whether the original error is nil before potentially overwriting it with a cleanup error.

**Where we used it:**
`internal/runner/runner.go`, the main request handler in `internal/api/handlers.go`. Workspace is created, cleanup is deferred immediately:

```go
workspace, err := CreateWorkspace(cfg.JailRoot)
if err != nil {
    return nil, err  // Cleanup skipped—workspace doesn't exist
}
defer func() {
    if rmErr := os.RemoveAll(workspace); rmErr != nil && err == nil {
        // Cleanup failed, but only report it if the original operation succeeded.
        // If the original operation failed (run error or build error), preserve that error.
        err = rmErr
    }
}()

// ... rest of handler: build, test, etc.
// If build fails (err set), cleanup runs and sees that err != nil, so doesn't overwrite it.
// If build succeeds but cleanup fails (rmErr set), err is nil, so we report the cleanup error.
// If both succeed, err remains nil.
```

This pattern correctly prioritizes errors: if both the operation and cleanup fail, report the operation error (cleanup is best-effort). If operation succeeds but cleanup fails, report the cleanup error.

**Why it works:**
The deferred function has access to the named return value `err` and can check its value. If `err != nil` (operation failed), don't overwrite it. If `err == nil` (operation succeeded), overwriting with cleanup error is acceptable.

---

## Table-driven tests for validation and error cases

**Context:**
A validation function needs to test many cases: valid inputs, invalid inputs, edge cases. Writing separate test functions for each case is repetitive. How to test all cases concisely?

**Pattern:**
Define a slice of test cases, each with inputs and expected output. Loop through and test each case.

**Where we used it:**
Throughout the codebase. Examples:
- `internal/validate/filename_test.go`: Tests filename validation against safe names, unsafe names, hidden files, empty strings, over-length.
- `internal/validate/flags_test.go`: Tests C++ flag validation against allowed flags, disallowed flags, mixed lists.
- `internal/runner/output_test.go`: Tests output truncation at various sizes (zero, negative, exact limit, above limit).

Example from `filename_test.go`:

```go
tests := []struct {
    name      string
    filename  string
    shouldErr bool
}{
    {"empty", "", true},
    {"dot", ".", true},
    {"dotdot", "..", true},
    {"hidden", ".bashrc", true},
    {"traversal", "../etc/passwd", true},
    {"valid", "main.py", false},
    {"valid with dash", "my-file.cpp", false},
    {"valid with underscore", "my_file.cpp", false},
    {"too long", strings.Repeat("a", 129), true},
}

for _, tc := range tests {
    t.Run(tc.name, func(t *testing.T) {
        err := IsValidFilename(tc.filename)
        if tc.shouldErr && err == nil {
            t.Error("expected error, got nil")
        }
        if !tc.shouldErr && err != nil {
            t.Errorf("unexpected error: %v", err)
        }
    })
}
```

Each test case is a struct with input and expected output. Loop uses `t.Run()` to create subtests, so failures are attributed to specific cases (e.g., "TestIsValidFilename/traversal FAIL").

**Why it works:**
- Concise: all cases in one place, easy to add new cases
- Clear: each case is obvious (name, input, expected output)
- Maintainable: failures pinpoint the exact case
- Scalable: adding 20 more cases requires only adding more struct literals to the slice

---

## Interface-based abstraction for swappable implementations

**Context:**
The language registry supports Python 3 and C++, but Stage 2 will add more languages. Also, Stage 2 might load language definitions from YAML instead of hardcoding them. How to design so handler code doesn't change when new languages or new definition sources are added?

**Pattern:**
Define an interface with methods representing language behavior. Implement the interface for each concrete language. Store implementations in a registry (map or slice). Handler code calls methods on the interface, not on concrete types.

**Where we used it:**
`internal/language/language.go` defines the Language interface:

```go
type Language interface {
    ID() string
    SourceFilename() string
    ArtifactFilename() string
    Build() BuildStep   // or nil if no build step
    Run() RunStep
    Limits() Limits
}
```

Concrete types `Py3` and `Cpp` implement this interface. Registry in `language.go` is `map[string]Language`:

```go
var registry = map[string]Language{
    "py3": &Py3{},
    "cpp": &Cpp{},
}
```

Handler code:

```go
lang := registry[req.Language]  // Retrieved as Language interface
if lang == nil {
    return 400, "unknown_language"
}
limits := lang.Limits()  // Interface method—doesn't care if language is Py3, Cpp, or YAML-loaded
build := lang.Build()    // Also interface method
```

In Stage 2, adding YAML-based language is transparent:
```go
yamlLang := NewLanguageFromYAML(yamlData)  // YAML-loaded struct, also implements Language interface
registry["java"] = yamlLang                // Same registry, same interface
// Handler code unchanged
```

**Why it works:**
- New implementations can be added without touching handler code
- Swapping implementations (e.g., YAML-based vs hardcoded) is transparent
- Testing is easy: mock a Language implementation
- Interface documents the contract: what methods must a language implement?

---

## Validation layers: pre-execution sync validation vs runtime outcomes

**Context:**
Some validation can happen before execution starts (language exists, filename is safe, source size is OK). Other outcomes happen during execution (compilation fails, test fails, timeout). These two categories should have different HTTP status codes (400 vs 200). How to structure the code to keep these layers separate?

**Pattern:**
1. **Sync validation layer (API handler):** Runs before execution. Validates request structure and semantics. Returns 400 if any check fails.
2. **Async execution layer (Runner):** Runs user code. Returns structured result with status codes (build success/failure, test success/failure).
3. **HTTP response layer:** Takes validation result (error or success) and execution result, returns appropriate HTTP status and response body.

**Where we used it:**
`internal/api/handlers.go`:

```go
// Step 1: Parse request
req, err := ParseRunRequest(r.Body)
if err != nil {
    return 400, "invalid_request"  // Malformed JSON
}

// Step 2: Sync validation
if err := ValidateRunRequest(req); err != nil {
    return 400, err  // Unknown language, unsafe filename, etc.
}

// Step 3: Execution (happens inside runner)
result := runner.Run(req)  // Can fail: build error, timeout, etc.

// Step 4: Return HTTP 200 with result status
return 200, result  // Execution succeeded; result.Status tells what happened with the code
```

If validation fails (step 2), return 400 immediately—don't try to execute. If execution fails (step 3), return 200 anyway—the server worked correctly, user's code didn't.

**Why it works:**
- Clear separation: HTTP layer talks to HTTP client, execution layer runs code
- Error semantics: 400 = client should fix the request, 200 = client's code failed
- Easy to test: validation functions are pure (no side effects), execution is isolated

---

## Capped output stream for resource limiting

**Context:**
A function produces output that might exceed a limit (e.g., subprocess writes too much to stdout). How to enforce the limit without reading unlimited data into memory?

**Pattern:**
Create a custom `io.Writer` that tracks bytes written and stops accepting writes after reaching a limit. Upstream code writes to this writer without knowing about the limit.

**Where we used it:**
`internal/runner/output.go` defines `cappedBuffer`:

```go
type cappedBuffer struct {
    buf     bytes.Buffer
    cap     int
    written int
}

func (cb *cappedBuffer) Write(p []byte) (int, error) {
    remaining := cb.cap - cb.written
    if remaining <= 0 {
        return len(p), nil  // Silently drop writes beyond cap
    }
    if len(p) > remaining {
        p = p[:remaining]  // Truncate to fit in remaining space
    }
    n, _ := cb.buf.Write(p)
    cb.written += n
    return n, nil
}
```

Usage:

```go
output := &cappedBuffer{cap: 65536}  // 64 KiB limit
cmd.Stdout = output
cmd.Run()
capturedOutput := output.buf.String()  // Max 64 KiB, even if subprocess writes more
```

Subprocess writes 1 GB to stdout, but cappedBuffer silently drops writes after 64 KiB. Subprocess doesn't error, doesn't know about the limit. Client gets exactly 64 KiB.

**Why it works:**
- Resource safe: prevents memory exhaustion even if upstream produces unlimited output
- Transparent: upstream code doesn't need to know about the cap
- Composable: cappedBuffer is just an io.Writer, works anywhere stdout/stderr is redirected
- Testable: easy to verify that truncation works correctly

---

## Configuration with environment variable overrides

**Context:**
A service has default configuration (port 8080, jail root /tmp/goboxd). These should be overridable for deployment flexibility. How to handle this cleanly?

**Pattern:**
1. Define a Config struct with fields for all configuration.
2. Have a Default() function that returns a Config with hardcoded defaults.
3. In main(), read environment variables and override defaults.
4. Pass the final config throughout the service.

**Where we used it:**
`internal/config/config.go`:

```go
type Config struct {
    Port     string
    JailRoot string
}

func Default() Config {
    return Config{
        Port:     "8080",
        JailRoot: "/tmp/goboxd",
    }
}
```

In `cmd/goboxd/main.go`:

```go
cfg := config.Default()
if port := os.Getenv("GOBOXD_PORT"); port != "" {
    cfg.Port = port
}
if jailRoot := os.Getenv("GOBOXD_JAIL_ROOT"); jailRoot != "" {
    cfg.JailRoot = jailRoot
}
```

Resource limits (3s wall time, 128 MiB memory) are not configurable—they're baked into language definitions per spec.

**Why it works:**
- Simple: default is obvious, overrides are explicit
- Testable: Default() returns a known configuration; tests can check env var override behavior
- Deployable: service works out-of-the-box or with env vars, no config files needed
- Extensible: adding more config is just adding new fields and env var checks

---

## Error wrapping with context

**Context:**
A function calls another function that returns an error. Reporting the error is useful, but reporting where it came from (which function, which operation) is more useful.

**Pattern:**
Wrap errors with context using fmt.Errorf or error messages, or use structured error types.

**Where we used it:**
Throughout the codebase, errors are wrapped with context:

```go
// Not good: just return the error
workspace, err := CreateWorkspace(cfg.JailRoot)
if err != nil {
    return err  // Unclear: was it permission denied? No space? Path doesn't exist?
}

// Better: wrap with context
workspace, err := CreateWorkspace(cfg.JailRoot)
if err != nil {
    return fmt.Errorf("create workspace in %s: %w", cfg.JailRoot, err)  // Now it's clear
}
```

Validation errors are wrapped with specific error codes:

```go
if !IsValidFilename(req.SourceFilename) {
    return fmt.Errorf("invalid_filename: must be single path component, max 128 chars")
}
```

API layer returns these wrapped errors to clients as error codes.

**Why it works:**
- Context: readers understand what was being attempted
- Debugging: error stack traces show the full call chain
- Testing: specific errors can be detected and asserted

---

## Structured responses with JSON tags

**Context:**
HTTP endpoints need to return JSON responses with specific field names (sometimes different from Go struct field names). How to ensure field names in JSON match the spec?

**Pattern:**
Define response structs with explicit JSON tags for each field.

**Where we used it:**
`internal/api/response.go` defines response structs:

```go
type RunResponse struct {
    Status string        `json:"status"`
    Build  BuildResult   `json:"build"`
    Tests  []TestResult  `json:"tests"`
}

type BuildResult struct {
    Status      string `json:"status"`
    Stdout      string `json:"stdout"`
    Stderr      string `json:"stderr"`
    DurationMs  int    `json:"duration_ms"`
}

type TestResult struct {
    Status       string `json:"status"`
    Stdout       string `json:"stdout"`
    Stderr       string `json:"stderr"`
    DurationMs   int    `json:"duration_ms"`
    MemoryPeakKb int    `json:"memory_peak_kb"`
}
```

JSON encoder automatically uses these tags:

```go
json.NewEncoder(w).Encode(RunResponse{
    Status: "accepted",
    Build: BuildResult{...},
    Tests: []TestResult{...},
})

// Output:
// {
//   "status": "accepted",
//   "build": { "status": "ok", "duration_ms": 0, ...},
//   "tests": [...]
// }
```

**Why it works:**
- Explicit: JSON field names are obvious from the struct definition
- Flexible: Go field names can differ from JSON field names (go_field vs json_field)
- Testable: tests can parse JSON and verify structure
- Matches spec: JSON output matches the spec schema exactly

---

## Summary of Patterns

| Pattern | Where Used | Why |
|---------|-----------|-----|
| Deferred cleanup | Workspace management | Ensures cleanup on all exit paths |
| Table-driven tests | All validation tests | Concise, clear, easy to add cases |
| Interface-based abstraction | Language registry | Transparent to add new implementations |
| Validation layers | API handler | Clear separation: 400 vs 200 semantics |
| Capped output | Output truncation | Safe from resource exhaustion |
| Configuration with env overrides | main.go, config.go | Simple, testable, deployable |
| Error wrapping | Error handling | Provides context for debugging |
| Structured JSON responses | API responses | Explicit field names, spec-compliant |

These patterns are specific enough that they could be applied to other similar projects (container-based code execution services, similar sandboxing needs, similar API layers).
