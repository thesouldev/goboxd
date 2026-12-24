<div align="center">

# goboxd

A Go HTTP service for executing untrusted code in isolated sandboxes

[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27-00ADD8.svg?logo=go&logoColor=white)](https://go.dev)
[![Docker](https://img.shields.io/badge/Docker-Required-2496ED.svg?logo=docker&logoColor=white)](https://www.docker.com)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](https://github.com/thesouldev/goboxd/pulls)

</div>

---

## Overview

goboxd compiles and runs untrusted code and returns the result as JSON. Each program runs in a separate [gVisor](https://gvisor.dev) sandbox with limits on CPU time, memory, processes and output. The output can be compared with an expected value or verified by a [custom harness](https://github.com/thesouldev/goboxd/wiki/Custom-Harnesses).

The service is stateless and requires no database. It supports [22 languages](https://github.com/thesouldev/goboxd/wiki/Toolchains) and rejects requests that exceed the available [CPU and memory](https://github.com/thesouldev/goboxd/wiki/Scheduling).

## Getting started

### Prerequisites

Docker with Compose v2 and make. Go and the linter run in containers.

### Installation

```sh
git clone https://github.com/thesouldev/goboxd.git
cd goboxd
make build
```

A full build takes several minutes. `make build LANGUAGES="c py3"` builds a subset of the languages.

### Usage

```sh
make run
```

The server listens on `127.0.0.1:8080` with the token `local-development`. Example request:

```sh
curl -H "Authorization: Bearer local-development" localhost:8080/v1/run -d '{
  "language": "py3",
  "source": "print(int(input()) * 2)",
  "tests": [{"stdin": "21", "expected": "42\n"}]
}'
```

## Documentation

The [wiki](https://github.com/thesouldev/goboxd/wiki) covers architecture, security and operation. The endpoints are described in the [API reference](https://thesouldev.github.io/goboxd/), and the development setup in the [development guide](docs/development.md).

## Contributing

Contributions are welcome. Open an issue to discuss substantial changes before sending a pull request.

## License

This project is distributed under the GNU General Public License v3.0. See [LICENSE](LICENSE) for the full text.
