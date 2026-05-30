# goboxd

A Go HTTP service that runs untrusted code inside nsjail Linux sandboxes and returns per-test results.

## How to run

Requires Docker. Everything else is inside the image.

```
make build        # build the Docker image (downloads nsjail, installs language runtimes)
make run          # start the server on :8080
make test         # run unit tests
make integration  # run end-to-end tests (server must be running)
make load         # run load benchmarks at 1/10/50/100 concurrent clients
make lint         # run golangci-lint
```

Quick check after `make run`:

```
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
curl http://localhost:8080/info
```

## HTTP framework

chi. It is stdlib-compatible, has zero external dependencies beyond the router itself, and composes cleanly with standard `http.Handler` middleware.

## Docs

- [API reference](docs/api.md)
- [Languages — how to add one](docs/languages.md)
- [Security audit](docs/security.md)
- [Benchmarks](docs/benchmarks.md)
- [Architecture](docs/architecture.md)

## Supported languages

| ID | Language |
|----|----------|
| py3 | Python 3 |
| bash | Bash |
| node | JavaScript (Node) |
| c | C |
| cpp | C++ |
| java | Java |
| verilog | Verilog |
| ruby | Ruby (bonus) |
| rust | Rust (bonus) |

## Adding a language

Edit `languages/languages.yaml` and add the runtime to the `Dockerfile`. No Go code changes. See [docs/languages.md](docs/languages.md).

## License

See [LICENSE](LICENSE).
