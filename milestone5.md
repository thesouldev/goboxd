# Milestone 5

Milestone 5 adds the Stage 1 language registry. It recognizes the two planned languages, attaches default filenames and limits, and lets `/run` reject unknown languages before later validation or execution work.

## What Was Added

- `internal/language/language.go` defines language data models:
  - `Definition`
  - `Kind`
  - `Command`
  - `Limits`
- `internal/language/registry.go` defines a small registry abstraction with:
  - `NewRegistry`
  - `DefaultRegistry`
  - `Lookup`
  - `All`
- The hardcoded Stage 1 registry now includes:
  - `py3` for Python 3
  - `cpp` for C++
- `/run` validation now checks the registry and returns `unknown_language` for unsupported language ids.
- Missing filenames are defaulted from the language definition after validation.
- C++ build flags are now validated against the language definition's build flag allow-list.
- Unit tests were added for registry lookup, unknown-language rejection, sorted language listing, invalid registry definitions, and API default filename behavior.

## Registered Languages

| ID | Name | Type | Default Source | Default Artifact |
|---|---|---|---|---|
| `py3` | Python 3 | Interpreted | `main.py` | none |
| `cpp` | C++ | Compiled | `main.cpp` | `main` |

## Default Limits

| Language Step | Wall Time | Memory | Max Processes |
|---|---:|---:|---:|
| Python 3 run | 3000 ms | 128 MiB | 64 |
| C++ build | 5000 ms | 1 GiB | 100 |
| C++ run | 3000 ms | 256 MiB | 64 |

## Command Definitions

Python 3 run command:

```text
python3 {source}
```

C++ build command:

```text
g++ {source} -o {artifact}
```

C++ run command:

```text
./{artifact}
```

These commands are definitions only. Actual workspace creation, command expansion, and execution start in later milestones.

## Plan Check Through Milestone 5

| Milestone | Plan Status | Notes |
|---|---|---|
| Milestone 1 | Done | Go module, executable entrypoint, package skeletons, config defaults, and Makefile targets exist. |
| Milestone 2 | Done | `net/http` server starts, `/healthz` returns JSON HTTP 200, and request logging writes to stdout. |
| Milestone 3 | Done | `/run` request and response models, JSON error shape, body size limit, and JSON decode validation exist. |
| Milestone 4 | Done | Filename, source size, test count, stdin/expected stdout size, flag, and limit validation exist with unit tests. |
| Milestone 5 | Done | Hardcoded `py3` and `cpp` definitions, registry lookup, default filenames, default limits, and unknown-language rejection exist. |

Later milestones are intentionally not implemented yet: workspace lifecycle, source writing, runner execution, nsjail command construction, status mapping, Docker, integration tests, and final docs.

## Verification

These checks passed:

```sh
make build
make test
make lint
```

Manual checks to run against `make run`:

```sh
curl -i -X POST http://localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"ruby","source":"puts 1","tests":[{"expected_stdout":"1\n"}]}'

curl -i -X POST http://localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"py3","source":"print(1)","tests":[{"expected_stdout":"1\n"}]}'

curl -i -X POST http://localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"cpp","source":"int main(){}","build":{"flags":["-O2","-std=c++20"]},"tests":[{"expected_stdout":""}]}'
```

The unknown language request should return HTTP 400. The valid `py3` and `cpp` requests should still return HTTP 501 until execution is implemented.
