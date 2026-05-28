<div align="center">

# goboxd

**A Go HTTP service for executing untrusted code in isolated sandboxes.**

[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.23-00ADD8.svg?logo=go&logoColor=white)](https://go.dev)
[![Docker](https://img.shields.io/badge/Docker-Required-2496ED.svg?logo=docker&logoColor=white)](https://www.docker.com)

</div>

---

## Overview

goboxd is an HTTP service written in Go that compiles and runs untrusted code inside Docker containers and returns the result. It supports both interpreted and compiled languages, enforces execution timeouts, and cleans up after every request.

## Quick Start

```sh
git clone https://github.com/thesouldev/goboxd.git
cd goboxd
make build   # build the Docker image
make run     # start the service on :8080
```

No Go toolchain or compilers are needed on the host — everything runs in containers.

## API Reference

### `GET /healthz`

Liveness probe. Returns `200 OK` with body `OK`.

```sh
curl http://localhost:8080/healthz
# OK
```

### `POST /run`

Execute source code in a supported language.

**Request body** (JSON):

| Field      | Type   | Required | Description                       |
|------------|--------|----------|-----------------------------------|
| `language` | string | ✓        | Language name (see table below)   |
| `code`     | string | ✓        | Source code to execute             |

**Response body** (JSON):

| Field       | Type   | Description                                     |
|-------------|--------|-------------------------------------------------|
| `stdout`    | string | Standard output from the program                |
| `stderr`    | string | Standard error from the program                 |
| `exit_code` | int    | Process exit code (`0` = success, `124` = timeout) |
| `error`     | string | Service-level error (empty on success)          |

**Example — interpreted language (Python):**

```sh
curl -s -X POST http://localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"python","code":"print(\"hello world\")"}' | jq .
```

```json
{
  "stdout": "hello world\n",
  "stderr": "",
  "exit_code": 0
}
```

**Example — compiled language (C):**

```sh
curl -s -X POST http://localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"c","code":"#include <stdio.h>\nint main(){printf(\"hello c\");return 0;}"}' | jq .
```

```json
{
  "stdout": "hello c",
  "stderr": "",
  "exit_code": 0
}
```

**Error responses:**

| Status | Condition                          |
|--------|------------------------------------|
| `400`  | Missing/empty `language` or `code`, unsupported language, malformed JSON |
| `405`  | Non-POST method                    |

## Supported Languages

| Language | Type        | Runtime     |
|----------|-------------|-------------|
| Python   | Interpreted | `python3`   |
| Bash     | Interpreted | `bash`      |
| Node.js  | Interpreted | `node`      |
| C        | Compiled    | `gcc`       |
| C++      | Compiled    | `g++`       |
| Java     | Compiled    | `javac` / `java` (class must be named `Main`) |

## Project Structure

```
.
├── cmd/goboxd/          binary entry point, server wiring
├── internal/
│   ├── executor/        language registry + code execution engine
│   ├── handlers/        HTTP handlers for /healthz and /run
│   └── models/          request / response types
├── tests/               integration tests
├── docs/                additional documentation
├── Dockerfile           multi-stage build (nsjail, Go, runtimes)
├── docker-compose.yml   dev services
└── Makefile             build / test / lint shortcuts
```

## Running Tests

```sh
make test          # unit tests (runs inside Docker)
make integration   # end-to-end tests
make lint          # golangci-lint
```

Unit tests for the executor package invoke real compilers and interpreters, so they run inside the Docker tools container where all runtimes are installed. Tests that require a missing binary are automatically skipped.

## Contributing

Contributions are welcome. Open an issue to discuss substantial changes before sending a pull request.

## License

This project is distributed under the GNU General Public License v3.0. See [LICENSE](LICENSE) for the full text.
