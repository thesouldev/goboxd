# Architecture

```text
HTTP client
   │ POST /v1/execute
   ▼
HTTP API ── validates JSON and file names ──► bounded semaphore
                                                │
                                                ▼
                                      NSJail executor
                                                │
                            temporary /work bind mount + fixed language command
                                                │
                                                ▼
                                  stdout/stderr result JSON
```

`internal/httpapi` owns HTTP concerns: body limits, JSON decoding, status codes, health checks, and the concurrency gate. `internal/languages` is the allow-list of supported languages and their compile/run commands. `internal/execution` validates source files, materialises them in a temporary directory, runs compilation and execution under `nsjail`, and returns bounded output.

The service deliberately has no endpoint that can specify a command line, container image, working directory, or host path. Adding a language means adding a reviewed registry entry with its required main file and fixed commands.
