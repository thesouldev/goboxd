# goboxd

`goboxd` is a Go HTTP service for compiling and running untrusted source code in an isolated `nsjail` sandbox. It is designed for coding exercises and automated evaluation where callers submit source files—not shell commands.

## Deliverables

- Versioned HTTP API with health, readiness, language discovery, and execution endpoints.
- Strict JSON and file-name validation, body/source/output limits, and bounded concurrency.
- Fixed language registry for Bash, C, C++, Java, Node.js, Python 3, and Verilog.
- `nsjail` execution with a temporary writable workspace, dropped identity, new network namespace, time limit, and address-space limit.
- Optional stdin test cases with expected-output checks.
- Unit tests and complete API, architecture, language, security, and benchmark documentation.

## Run it

```sh
git submodule update --init --recursive
make build
make run
```

The service listens on `http://localhost:8080`. Docker is required because the sandbox is Linux-specific.

```sh
curl http://localhost:8080/healthz
curl http://localhost:8080/v1/languages
curl -X POST http://localhost:8080/v1/execute \
  -H 'Content-Type: application/json' \
  --data '{"language":"python3","files":[{"name":"main.py","content":"print(1 + 1)"}]}'
```

## Development

All project commands run inside Docker:

- `make test` — unit tests
- `make integration` — integration and E2E checks
- `make lint` — static analysis
- `make fmt` — format Go code
- `make save` / `make load` — export or import the image

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `GOBOXD_ADDR` | `:8080` | Listening address |
| `GOBOXD_MAX_CONCURRENT` | `2` | Maximum executions allowed at once |
| `GOBOXD_NSJAIL_BIN` | `nsjail` | Sandbox binary path |

See [API](docs/api.md), [architecture](docs/architecture.md), [security](docs/security.md), [languages](docs/languages.md), and [benchmarks](docs/benchmarks.md).
