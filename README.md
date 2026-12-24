<div align="center">

# goboxd

**A Go HTTP service for executing untrusted code in isolated sandboxes.**

[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27-00ADD8.svg?logo=go&logoColor=white)](https://go.dev)
[![Docker](https://img.shields.io/badge/Docker-Required-2496ED.svg?logo=docker&logoColor=white)](https://www.docker.com)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](https://github.com/thesouldev/goboxd/pulls)

</div>

---

## Overview

goboxd is an HTTP service written in Go that compiles and runs untrusted code inside isolated sandboxes and returns the result. Test cases can check the output against what is expected.

## Features

- 22 languages, each defined by [one directory](docs/toolchains.md)
- One [gVisor](https://gvisor.dev) sandbox per compile and per test, with time, memory, process and output limits
- Verdicts based on exit codes and kernel counters, not on program output
- [Evaluator scripts](docs/evaluators.md) for exercises that require a database or a web server
- Admission control with load shedding
- Stateless, without a database

## Getting started

### Prerequisites

- Docker with Compose v2

No Go toolchain or system dependencies are required on the host. Everything runs in containers.

### Installation

```sh
git clone https://github.com/thesouldev/goboxd.git
cd goboxd
make build
```

### Usage

```sh
make run          # start the service on 127.0.0.1:8080
make test         # run unit tests
make integration  # run end to end tests
make lint         # run static analysis
make bench        # measure the cost of gVisor
make load         # simulate a burst of submissions
make fuzz         # fuzz request parsing
```

```sh
curl -H "Authorization: Bearer local-development" localhost:8080/v1/run -d '{
  "language": "py3",
  "source": "print(int(input()) * 2)",
  "tests": [{"stdin": "21", "expected": "42\n"}]
}'
```

A full build takes several minutes. `make build LANGUAGES="c py3"` builds a subset.

## Documentation

- [API](docs/api.md)
- [Evaluator scripts](docs/evaluators.md)
- [Toolchains and adding a language](docs/toolchains.md)
- [Security](docs/security.md)
- [Operations](docs/operations.md)
- [Architecture](docs/architecture.md)
- [Benchmarks](docs/benchmarks.md)

## Contributing

Contributions are welcome. Open an issue to discuss substantial changes before sending a pull request.

## License

This project is distributed under the GNU General Public License v3.0. See [LICENSE](LICENSE) for the full text.
