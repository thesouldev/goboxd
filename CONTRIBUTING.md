# Contributing to goboxd

Thanks for your interest! Here's how to get started.

## Setup

1. Install [Docker](https://docs.docker.com/get-docker/) (that's it — no Go or compilers needed on your machine)
2. Fork the repo and clone your fork
3. Run `make build` to build the image

## Development

```sh
make run           # start the server on :8080
make test          # run all unit tests
make lint          # run the linter
```

Everything runs inside Docker, so you don't need to install any language runtimes.

## Adding a Language

1. Add an entry to `languages.yaml` (no Go code changes needed!)
2. Add the runtime to the `Dockerfile` (both the `builder` and `runtime` stages)
3. Write a test in `internal/executor/executor_test.go`
4. Update the supported languages table in `README.md`

Example — adding Ruby to `languages.yaml`:

```yaml
  ruby:
    extension: ".rb"
    run: ["ruby", "{file}"]
```

## Pull Requests

- Keep PRs focused — one feature or fix per PR
- Write tests for new behaviour
- Follow the existing code style (run `make lint` to check)
- Use clear commit messages: `feat(executor): add Ruby support`

## Reporting Issues

Open a GitHub issue with:
- What you expected to happen
- What actually happened
- Steps to reproduce

## Code of Conduct

Be kind and constructive. We're all here to learn and build.
