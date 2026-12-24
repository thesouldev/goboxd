# Architecture

goboxd is stateless. Each request contains all of its input, and no data is kept after the response.

| Package | Responsibility |
|---|---|
| `internal/api` | Authentication, request validation, JSON encoding |
| `internal/engine` | Compile and test execution, verdicts |
| `internal/scheduler` | CPU slot and memory allocation, load shedding |
| `internal/sandbox` | gVisor execution, limits, cleanup |
| `internal/language` | Loading of `toolchains/*/language.yaml` |
