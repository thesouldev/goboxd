# Supported Languages

## Stage 1 Languages

goboxd Stage 1 supports two languages: one interpreted, one compiled. This covers both execution shapes the service needs to handle.

### Python 3 (`py3`)

| Property | Value |
|----------|-------|
| ID | `py3` |
| Display name | Python 3 |
| Type | Interpreted |
| Default source filename | `main.py` |
| Build step | None |
| Run command | `python3 {source}` |
| Wall time (run) | 3 seconds |
| Memory (run) | 128 MiB |
| Max processes (run) | 64 |
| Build flag allow-list | N/A |

Python 3 has no build step. The source file is executed directly via `python3`. The run command receives the source filename as its only argument.

### C++ (`cpp`)

| Property | Value |
|----------|-------|
| ID | `cpp` |
| Display name | C++ |
| Type | Compiled |
| Default source filename | `main.cpp` |
| Default artifact filename | `main` |
| Build command | `g++ {source} -o {artifact} [flags]` |
| Run command | `./{artifact}` |
| Wall time (build) | 5 seconds |
| Memory (build) | 1 GiB |
| Max processes (build) | 100 |
| Wall time (run) | 3 seconds |
| Memory (run) | 256 MiB |
| Max processes (run) | 64 |

**Build flag allow-list:**

| Flag | Purpose |
|------|---------|
| `-O0` | No optimization |
| `-O1` | Basic optimization |
| `-O2` | Standard optimization |
| `-O3` | Aggressive optimization |
| `-Wall` | Enable common warnings |
| `-Wextra` | Enable extra warnings |
| `-std=c++17` | C++17 standard |
| `-std=c++20` | C++20 standard |

Flags not in this list are rejected with HTTP 400 (`disallowed_flag`). This prevents compiler-flag injection attacks like `-fplugin=...` or `-Wl,...`.

---

## How languages are defined

In Stage 1, languages are hardcoded in `internal/language/registry.go` as `Definition` structs. Each definition includes:

- **ID**: The API identifier used in `POST /run` requests.
- **DisplayName**: Human-readable name for `/info` responses.
- **Kind**: `interpreted` or `compiled`.
- **DefaultSourceFilename**: Used when the request omits `source_filename`.
- **DefaultArtifactFilename**: For compiled languages; used when request omits `artifact_filename`.
- **BuildCommand**: Command template with `{source}` and `{artifact}` placeholders. `nil` for interpreted languages.
- **RunCommand**: Command template with `{source}` or `{artifact}` placeholders.
- **DefaultBuildLimits / DefaultRunLimits**: Resource constraints passed to nsjail.
- **BuildFlagAllowList**: Set of exact flags permitted in `build.flags`.

See [registry.go](../internal/language/registry.go) for the source.

---

## Adding a new language (Stage 2 preview)

Stage 2 will load language definitions from YAML instead of hardcoding them. The target format:

```yaml
languages:
  - id: bash
    name: Bash
    source_filename: script.sh
    run:
      cmd: /bin/bash
      args: ["{{source}}"]
      limits:
        wall_time_s: 5
        memory_kb: 65536
        max_processes: 32
```

Adding a language should require:

1. One YAML block in `config/languages.yaml`.
2. Installing the language toolchain in the Dockerfile.
3. A smoke test that the toolchain is available (`--version` check).
4. No Go code changes.

The language registry interface (`Registry.Lookup`, `Registry.All`) is already abstracted to support this. The HTTP layer and runner don't care whether languages come from code or config files.

---

## Language-specific notes

### Python 3

- Python's `print()` adds a trailing newline by default. Tests should include `\n` in `expected_stdout`.
- Python startup time inside nsjail is 50-200ms, which dominates for short programs.
- Memory usage is higher than compiled languages due to interpreter overhead. The 128 MiB default handles most programs.

### C++

- Build time depends on includes. `<iostream>` adds ~100ms; header-only libraries take longer.
- The artifact is a statically or dynamically linked ELF binary. Dynamic linking requires that the runtime image has the right `libstdc++` and `libc` versions (handled by the Dockerfile).
- nsjail mounts `/usr/lib` and `/usr/include` read-only for compilation. The source and artifact live in the writable workspace.

---

## Planned Stage 2 languages

The spec lists seven in-scope languages. Stage 1 covers two; the remaining five are planned for Stage 2:

| Language | ID | Type | Notes |
|----------|-----|------|-------|
| C | `c` | Compiled | Similar to C++ but uses `gcc` |
| Java | `java` | Compiled | Needs `source_filename_strategy: from_request` |
| Bash | `bash` | Interpreted | Simple run path |
| JavaScript (Node) | `node` | Interpreted | Uses `node` runtime |
| Verilog | `verilog` | Compiled | Uses `iverilog` + `vvp` two-step process |

Java is the most complex addition: it requires the request to supply `source_filename` (must match the public class name) and `artifact_filename` (the class name without `.class`). This is why the language definition includes `source_filename_strategy` and `artifact_filename_strategy` fields.
