# goboxd Architecture

## Overview

`goboxd` is a layered HTTP service for safely executing untrusted code. It separates concerns into distinct packages, each with clear responsibilities:

1. **HTTP layer** (`api/`): Validates and decodes JSON requests
2. **Runner layer** (`runner/`): Orchestrates build, test, and cleanup
3. **Language layer** (`language/`): Registry of supported languages
4. **Sandbox layer** (`sandbox/`): Constructs `nsjail` isolation commands
5. **Validation layer** (`validate/`): Pure filename and flag validation
6. **Config layer** (`config/`): Runtime configuration defaults

This architecture makes it easy to:
- Test each layer independently (unit tests)
- Swap the sandbox backend (e.g., replace `nsjail` with Docker later)
- Add new languages without changing HTTP layer
- Migrate from hardcoded languages to YAML config (Stage 2)

---

## Request Flow

```
User Request
    ↓
[HTTP] GET /healthz
    ↓ Response: {"status": "ok"}

User Request
    ↓
[HTTP] POST /run (JSON request)
    ↓
[API] Decode JSON body
    ├─ Check JSON is valid
    ├─ Enforce body size limit
    └─ Check for exactly one JSON object
    ↓
[API] Validate request fields
    ├─ Check language exists in registry
    ├─ Check source size, test count, stdin/output sizes
    ├─ Check filenames are safe (no path traversal)
    └─ Check flags are in allow-list
    ↓
[API] Look up language definition
    ├─ Find compile command for C++
    ├─ Find run command for Python 3 or C++
    └─ Get default resource limits
    ↓
[API] Apply defaults
    ├─ Use language's default filenames
    ├─ Merge user limits with language defaults
    └─ Convert API request to runner.Request
    ↓
[Runner] Create workspace
    ├─ Generate unique temp directory
    ├─ Ensure cleanup will happen (defer)
    └─ Create workspace under jail root
    ↓
[Runner] Write source file
    ├─ Validate filename (safe path)
    └─ Write source with 0o600 permissions
    ↓
[Runner] Build (if needed)
    ├─ Expand command: "g++ {source} -o {artifact} [flags]"
    ├─ Create nsjail command with build limits
    ├─ Run inside sandbox
    ├─ Capture stdout, stderr, duration, exit code
    ├─ Check: did it timeout? did it exit non-zero?
    └─ Return build status (ok / failed)
    ↓
[Runner] If build failed:
    ├─ Mark all tests as "not_executed"
    └─ Skip to cleanup
    ↓
[Runner] For each test:
    ├─ Expand run command: "./{artifact}" or "python3 {source}"
    ├─ Create nsjail command with run limits
    ├─ Pass test stdin to program stdin
    ├─ Run inside sandbox
    ├─ Capture stdout, stderr, duration, exit code
    ├─ Compare captured stdout with expected_stdout
    ├─ Determine test status:
    │  ├─ exit 0 + stdout matches → "accepted"
    │  ├─ exit 0 + stdout differs → "wrong_output"
    │  ├─ exit 0 + stdout matches after trimming → "output_whitespace_mismatch"
    │  ├─ timeout → "time_exceeded"
    │  ├─ memory limit hit → "memory_exceeded"
    │  ├─ exit non-zero → "runtime_error"
    │  └─ internal error → "internal_error"
    └─ Append test result
    ↓
[Runner] Clean up workspace
    ├─ Remove workspace directory tree
    └─ Always happens (even on error, via defer)
    ↓
[Runner] Determine top-level status
    ├─ If build failed → "build_failed"
    ├─ If any internal error → "internal_error"
    └─ If first failing test has status X → X
    ↓
[API] Convert result to JSON response
    ├─ Include build result
    ├─ Include all test results
    ├─ Include top-level status
    └─ Send HTTP 200 with response body
    ↓
Response to user
```

---

## Package Responsibilities

### `cmd/goboxd/main.go`

**Purpose:** Executable entrypoint.

**Responsibilities:**
- Parse environment for config (done by `config.Default()`)
- Create HTTP server with language registry and runner
- Start listening
- Log startup messages and server errors

**Key code:**
```go
func main() {
    cfg := config.Default()  // Read GOBOXD_* env vars
    logger := log.New(os.Stdout, "", log.LstdFlags)
    server := api.NewServer(cfg, logger)
    logger.Printf("goboxd listening on %s", server.Addr())
    if err := server.ListenAndServe(); err != nil {
        logger.Fatalf("server failed: %v", err)
    }
}
```

### `internal/api/`

**Purpose:** HTTP request/response handling.

**Key Files:**
- `server.go` - HTTP server setup, route registration
- `handlers.go` - GET /healthz, POST /run handlers
- `request.go` - Request struct models
- `response.go` - Response struct models
- `errors.go` - Error response codes and helpers
- `validation_test.go` - Request validation tests

**Responsibilities:**
- Receive HTTP requests
- Parse JSON bodies
- Validate fields (size, count, content)
- Look up language definitions
- Convert API request to runner request
- Call runner.Run()
- Handle errors (400 for request errors, 500 for server errors)
- Return JSON responses

**Validation Steps:**
1. Parse JSON (`Decode`)
2. Check exactly one JSON object
3. Language exists
4. Source present and under size limit
5. Tests present and under count limit
6. Each test's stdin/expected_stdout under size limit
7. Filenames are safe
8. Flags are in allow-list
9. Limit overrides are reasonable

### `internal/runner/`

**Purpose:** Build and test orchestration.

**Key Files:**
- `runner.go` - Run() method that orchestrates build and tests
- `workspace.go` - Workspace creation and cleanup
- `command.go` - Command expansion and nsjail execution
- `output.go` - Output truncation with cappedBuffer
- `status.go` - Status determination logic

**Responsibilities:**
- Create unique workspace directory
- Write source file safely
- Build (if language has build command)
- Run each test with stdin
- Capture output and exit code
- Determine test status
- Determine top-level status
- Clean up workspace (always, even on error)

**Key Interfaces:**
```go
type Runner interface {
    Run(context.Context, Request) (Result, error)
}

type LocalRunner struct {
    JailRoot string
    MaxCapturedStdoutBytes int64
    MaxCapturedStderrBytes int64
}
```

### `internal/language/`

**Purpose:** Language definitions and registry.

**Key Files:**
- `language.go` - Definition struct, command templates, limits
- `registry.go` - Registry lookup by ID
- `registry_test.go` - Registry tests

**Responsibilities:**
- Define each language (py3, cpp, ...)
- Store build/run commands with placeholders
- Store default resource limits
- Store build flag allow-lists
- Provide registry lookup by ID

**Key Structs:**
```go
type Definition struct {
    ID                    string
    DisplayName           string
    Kind                  string  // "interpreted" or "compiled"
    DefaultSourceFilename string
    BuildCommand          *Command
    RunCommand            Command
    DefaultBuildLimits    Limits
    DefaultRunLimits      Limits
    BuildFlagAllowList    []string
}

type Command struct {
    Program string
    Args    []string  // May contain {source}, {artifact}
}

type Limits struct {
    WallTimeMS   int64
    MemoryKB     int64
    MaxProcesses int64
}
```

### `internal/sandbox/`

**Purpose:** nsjail command construction and execution.

**Key Files:**
- `nsjail.go` - nsjail command building
- `limits.go` - Limit struct definitions

**Responsibilities:**
- Build nsjail CLI command from limits and program
- Execute nsjail with proper isolation
- Capture stdout/stderr from child process
- Detect timeout from context
- Return exit code

**Key Functions:**
```go
func Execute(
    ctx context.Context,
    cmd *exec.Cmd,
    limits Limits,
    stdoutCap int64,
    stderrCap int64,
) (exitCode int, stdout string, stderr string, timedOut bool, err error)
```

### `internal/config/`

**Purpose:** Runtime configuration.

**Responsibilities:**
- Define default values
- Read environment variables (`GOBOXD_PORT`, `GOBOXD_JAIL_ROOT`)
- Return Config struct with all settings

**Key Struct:**
```go
type Config struct {
    Port                   string
    JailRoot               string
    MaxSourceBytes         int64
    MaxTests               int
    MaxStdinBytes          int64
    MaxExpectedStdoutBytes int64
    MaxCapturedStdoutBytes int64
    MaxCapturedStderrBytes int64
}

func Default() Config {
    // Read env vars with fallback to hardcoded defaults
}
```

### `internal/validate/`

**Purpose:** Pure validation logic.

**Key Files:**
- `filename.go` - Filename validation (no path traversal)
- `flags.go` - Build flag allow-list checking

**Responsibilities:**
- Check filenames don't escape workspace
- Check flags are in allow-list
- Return descriptive errors

**Key Functions:**
```go
func Filename(name string) error
func Flags(flags []string, allowList []string) ([]string, error)
```

---

## Sandbox Isolation with nsjail

Each build and test runs inside an `nsjail` sandbox:

```
┌─ Host
│
├─ goboxd process
│  └─ Creates workspace at /tmp/goboxd/run-abc123/
│     ├─ main.cpp (source file)
│     └─ main (compiled artifact)
│
└─ nsjail sandbox (isolated environment)
   ├─ Private mount of workspace
   ├─ Read-only mounts of /usr (for compilers, libraries)
   ├─ Private /proc, /dev, /sys
   ├─ Resource limits: memory, CPU time, process count
   ├─ Network namespace (no network)
   └─ User namespace (unprivileged)
```

**Benefits:**
- Build/test code cannot escape workspace
- Cannot access host filesystem
- Cannot spawn unlimited processes
- Cannot allocate unlimited memory
- Wall-time limits prevent infinite loops
- Network isolated

---

## Error Handling Strategy

**User-code errors** (compilation error, wrong output, timeout):
- Return HTTP 200
- Include error in response status and tests
- Example: `{"status": "build_failed", "build": {"status": "failed", ...}, ...}`

**Request errors** (bad JSON, bad language, etc.):
- Return HTTP 400
- Include error object with code and message
- Example: `{"error": {"code": "unknown_language", "message": "..."}}`

**Server errors** (cannot create workspace, nsjail fails):
- Return HTTP 500
- Include error object with code and message
- Example: `{"error": {"code": "workspace_error", "message": "..."}}`

**Rationale:** Separating user-code outcomes (200) from request/server errors (400/500) lets clients distinguish "my code failed" from "I made a bad request" from "the server is broken".

---

## Testing Strategy

### Unit Tests (fast, no Docker)

- **Config**: Defaults and environment variables
- **Validation**: Filenames, flags, request fields
- **Output**: Truncation and capping behavior
- **Status**: Status determination logic
- **Workspace**: Path safety and temp file handling
- **Language**: Registry lookup

These run in ~500ms without Docker.

### Integration Tests (full stack, Docker)

- **API endpoints**: HTTP layer with real runner
- **Python 3**: Accepted, wrong output cases
- **C++**: Accepted, build failure cases
- **Error cases**: Unknown language, invalid filename, etc.

These require `docker compose up` and take ~10–20 seconds.

---

## Data Flow Diagram

```
Request JSON
    ↓
api.handlers.decodeRunRequest()
    ├─ JSON → RunRequest struct
    ├─ Validate all fields
    ├─ Check language in registry
    └─ Apply language defaults
    ↓
runner.Request {
    Language Definition,
    source, source_filename, artifact_filename,
    Build step (flags + limits),
    Run step (flags + limits),
    Tests []
}
    ↓
LocalRunner.Run()
    ├─ Create workspace (temp dir)
    ├─ Write source file
    ├─ Build (if needed)
    │  ├─ Expand command: g++ main.cpp -o main
    │  ├─ sandbox.Execute(nsjail command)
    │  └─ Capture build result
    ├─ For each test:
    │  ├─ Expand command: ./main
    │  ├─ Pass stdin
    │  ├─ sandbox.Execute(nsjail command)
    │  ├─ Capture output, exit code, duration
    │  ├─ Compare output vs expected
    │  └─ Determine status
    ├─ Cleanup (defer)
    └─ Return Result {
       Build result,
       []Test results,
       Top-level status
    }
    ↓
Response JSON
```

---

## Stage 2 Extension Points

The current design makes it easy to extend:

### Add a New Language

1. Add Definition to `language.DefaultDefinitions()` in `language/language.go`
2. Register build/run commands with placeholders
3. Set default limits
4. Set flag allow-list
5. No HTTP layer changes needed

### Swap Sandbox Backend

1. Create new implementation of `sandbox.Execute()`
2. Update `runner/command.go` to use it
3. Or create Docker-backed runner alongside LocalRunner

### Load Languages from YAML

1. Create `language.LoadFromFile()`
2. Update `api.NewServer()` to call it
3. HTTP layer unchanged

### Add Request Queuing

1. Create `queue.go` in runner
2. Update handlers to push to queue instead of calling runner directly
3. Queue processes requests in separate goroutine with rate limiting

---

## Deployment Model

**Stage 1:** Single-threaded in a container. One request at a time.

```
Host:8080 → docker container:8080 → goboxd process
                                      └─ run request 1
                                      └─ clean up
                                      └─ run request 2
```

**Stage 2+:** Could add goroutine-per-request or request queue.

---

## Performance Characteristics

**Startup:** ~100ms (parse config, create registry, start HTTP server)

**Per-Request:**
- JSON decode: ~1ms
- Validation: ~1ms
- Workspace create: ~5ms
- C++ build: 50–200ms (depends on source complexity)
- Python 3 run: 5–50ms
- C++ run: 2–10ms
- Workspace cleanup: ~10ms

**Total:** 75–300ms depending on language and source.

---

## Security Considerations

### Stage 1 Mitigations

1. **nsjail isolation**: Untrusted code runs in a separate namespace
2. **Filesystem isolation**: Workspace mounted read-only outside jail, writable inside
3. **Resource limits**: Wall time, memory, process count enforced
4. **Filename validation**: No path traversal (filename must be single component)
5. **Flag validation**: Only safe compiler flags allowed
6. **Size limits**: Request size, source size, output size all capped
7. **Cleanup**: Workspace always deleted before return

### Known Limitations

- nsjail requires kernel namespaces (Linux only)
- No sandboxing on macOS (Stage 1 runs locally without nsjail)
- No multi-user isolation (all code runs as same user)
- No rate limiting (DOS risk)
- No authentication (no user identity)

### Stage 2+ Hardening

- Load balancer for DOS prevention
- Authentication and authorization
- Per-user quotas
- Audit logging
- More aggressive resource limits
- Denial-of-service throttling

---

## References

- [nsjail Documentation](https://github.com/google/nsjail)
- Linux namespaces: `man namespaces`
- Go `os/exec`: https://golang.org/pkg/os/exec/
