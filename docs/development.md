# Development

The design is documented in the [wiki](https://github.com/thesouldev/goboxd/wiki), and the endpoints in the [API reference](https://thesouldev.github.io/goboxd/).

## Prerequisites

- Docker with Compose v2
- make

Go and the linter run in containers.

## Getting started

```sh
git clone https://github.com/thesouldev/goboxd.git
cd goboxd
make build LANGUAGES="c py3"
make run LANGUAGES="c py3"
```

The first build with all languages takes several minutes. The server listens on `127.0.0.1:8080` with the token `local-development`:

```sh
curl -H "Authorization: Bearer local-development" localhost:8080/v1/languages
```

## Commands

| Command | Purpose |
|---|---|
| `make build` | Build the server image |
| `make run` | Start the server |
| `make test` | Run unit tests with the race detector |
| `make lint` | Run static analysis |
| `make integration` | Run end-to-end tests with all languages |
| `make fuzz` | Fuzz request parsing for 30 seconds |
| `make load` | Simulate a burst of requests |
| `make bench` | Compare gVisor with native execution |

`ARGS` passes flags to `make load` and `make bench`, for example `make load ARGS="-clients 500"`.

## Structure

| Directory | Contents |
|---|---|
| `api` | OpenAPI specification and its web page |
| `cmd/goboxd` | Server |
| `cmd/run-untrusted` | Helper that runs untrusted code inside a harness sandbox |
| `internal` | API, engine, scheduler, sandbox, language loader |
| `toolchains` | One directory per language |
| `examples` | Custom harnesses and a custom toolchain |
| `tests` | Integration, load and benchmark programs |

## Contributing

Changes require successful runs of `make lint`, `make test` and `make integration`. CI runs the same commands on every pull request.

Commit messages are one line, in lower case. [Toolchains](https://github.com/thesouldev/goboxd/wiki/Toolchains#adding-a-language) describes the steps to add a language.
