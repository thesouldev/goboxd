<div align="center">

# goboxd

**Run code safely over HTTP — in any language, inside Docker.**

[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.23-00ADD8.svg?logo=go&logoColor=white)](https://go.dev)
[![Docker](https://img.shields.io/badge/Docker-Required-2496ED.svg?logo=docker&logoColor=white)](https://www.docker.com)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](https://github.com/thesouldev/goboxd/pulls)

</div>

---

goboxd is a small Go server that takes source code via HTTP, runs it inside a Docker container, and gives you back the output. It handles both interpreted languages (Python, Bash, Node.js) and compiled ones (C, C++, Java) — with timeouts and automatic cleanup.

## Quick Start

You only need Docker. No Go, no compilers — everything runs in containers.

```sh
git clone https://github.com/thesouldev/goboxd.git
cd goboxd
make build        # build the image
make run          # start on :8080
```

Try it:

```sh
# health check
curl localhost:8080/healthz
# OK

# run some Python
curl -s -X POST localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language": "python", "code": "print(\"hello world\")"}' | jq .
```

```json
{
  "stdout": "hello world\n",
  "stderr": "",
  "exit_code": 0
}
```

Compiled languages work too:

```sh
curl -s -X POST localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language": "c", "code": "#include <stdio.h>\nint main() { printf(\"hi\"); return 0; }"}' | jq .
```

```json
{
  "stdout": "hi",
  "stderr": "",
  "exit_code": 0
}
```

## API

### `GET /healthz`

Liveness probe. Returns `200 OK` if the process is alive.

### `GET /readyz`

Readiness probe. Returns `200` with a JSON body listing every language and whether its runtime is available. Returns `503` if any runtime is missing.

```sh
curl -s localhost:8080/readyz | jq .
```

```json
{
  "ready": true,
  "runtimes": [
    { "language": "python", "ready": true, "runtime": "python3" },
    { "language": "c", "ready": true, "runtime": "gcc" }
  ]
}
```

### `POST /run`

Send code, get output.

**Request:**

```json
{
  "language": "python",
  "code": "print(2 + 2)"
}
```

**Response:**

```json
{
  "stdout": "4\n",
  "stderr": "",
  "exit_code": 0
}
```

| Field       | Type   | Description |
|-------------|--------|-------------|
| `stdout`    | string | What the program printed to stdout |
| `stderr`    | string | What the program printed to stderr |
| `exit_code` | int    | `0` = success, `124` = timed out |
| `error`     | string | Only set if something went wrong on our end |

**Errors:**

| Status | When |
|--------|------|
| `400`  | Missing `language` or `code`, unsupported language, bad JSON |
| `405`  | Not a POST request |

## Supported Languages

Languages are defined in [`languages.yaml`](languages.yaml) — no recompile needed to add one.

| Language | Key      | How it runs |
|----------|----------|-------------|
| Python   | `python` | `python3`   |
| Bash     | `bash`   | `bash`      |
| Node.js  | `node`   | `node`      |
| C        | `c`      | `gcc` → run binary |
| C++      | `cpp`    | `g++` → run binary |
| Java     | `java`   | `javac` → `java` (class must be named `Main`) |

To add a language, edit `languages.yaml`, install the runtime in the `Dockerfile`, and rebuild.

## Project Layout

```
cmd/goboxd/        → entry point + server config
internal/
  executor/        → loads languages.yaml, compiles and runs code
  handlers/        → HTTP handlers (/healthz, /readyz, /run)
  models/          → request/response types
languages.yaml     → language registry (edit this to add languages)
tests/             → integration tests
Dockerfile         → multi-stage build
docker-compose.yml → local dev setup
Makefile           → shortcuts
```

## Tests

```sh
make test          # unit tests (in Docker)
make lint          # linter
```

Tests that need a compiler (like the C test) will skip automatically if you run them outside Docker.

## Contributing

PRs are welcome! For big changes, open an issue first so we can talk it through. See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

[GPL v3](LICENSE)
