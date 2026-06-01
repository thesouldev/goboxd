# Milestone 1

Milestone 1 initializes the Go project only. It does not add HTTP behavior, request parsing, validation, language execution, sandboxing, Docker, or tests.

## What Was Added

- `go.mod` starts the Go module as `goboxd`.
- `cmd/goboxd/main.go` is now a small executable entrypoint.
- `internal/config/config.go` defines a simple `Config` object and Stage 1 defaults.
- Existing internal folders now contain valid Go package skeletons.
- `Makefile` adds common project commands.
- `.gitignore` ignores local build artifacts.

## Config Defaults

The default config currently contains:

- Port: `8080`
- Jail root: `/tmp/goboxd`
- Max source size: `256 KiB`
- Max tests: `50`
- Max stdin per test: `64 KiB`
- Max expected stdout per test: `64 KiB`
- Max captured stdout: `64 KiB`
- Max captured stderr: `64 KiB`

## Makefile Commands

- `make build` builds the local binary at `bin/goboxd`.
- `make run` runs the current entrypoint.
- `make test` runs `go test ./...`.
- `make lint` runs `go vet ./...`.
- `make clean` removes local build artifacts and the project-local Go build cache.
- `make integration`, `make docker-build`, and `make docker-run` are placeholders for later milestones.

## Verification

The expected Milestone 1 check is:

```sh
make build
```

That should produce the `bin/goboxd` binary. The service does not listen for HTTP requests yet; that starts in Milestone 2.
