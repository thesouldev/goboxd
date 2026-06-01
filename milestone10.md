# Milestone 10

Milestone 10 adds Docker support. The project now builds a container image that includes the compiled Go service, Python 3, a C++ compiler, and nsjail built from source. The image can run the service and execute Python/C++ `/run` requests through nsjail.

## What Was Added

- `Dockerfile` with three stages:
  - `nsjail-builder` builds nsjail from the Google source repository.
  - `app-builder` compiles the `goboxd` Go binary.
  - final runtime image installs Python 3, `g++`, nsjail runtime libraries, and the compiled Go binary.
- `.dockerignore` to keep build context small.
- `Makefile` Docker variables:
  - `IMAGE`
  - `HOST_PORT`
  - `CONTAINER_PORT`
- `make docker-build` now builds the image.
- `make docker-run` now starts the image with the privileges nsjail needs.
- The nsjail executor now resolves bare command names through `/usr/bin/env`, so commands like `python3` and `g++` work under nsjail's `execve` behavior.
- nsjail now uses `--really_quiet` so nsjail warnings do not pollute user-code stderr.
- Unit tests were added for sandbox child command wrapping.

## Docker Image Contents

The final image includes:

- `/usr/local/bin/goboxd`
- `/usr/local/bin/nsjail`
- Python 3
- `g++`
- nsjail runtime libraries
- jail root directory at `/tmp/goboxd`

The image exposes port `8080` and starts `goboxd` as its entrypoint.

## Makefile Usage

Build the image:

```sh
make docker-build
```

Run the image:

```sh
make docker-run
```

The default image name is:

```text
goboxd:stage1
```

The default run command maps host port `8080` to container port `8080` and uses `--privileged`, because nsjail needs Linux namespace and mount capabilities inside the container.

These can be overridden:

```sh
make docker-build IMAGE=goboxd:local
make docker-run IMAGE=goboxd:local HOST_PORT=18080
```

## Current Docker Behavior

Inside the container:

1. `goboxd` starts on `:8080`.
2. `/healthz` returns HTTP 200.
3. `/run` validates the request.
4. A temporary workspace is created under `/tmp/goboxd`.
5. Source is written into the workspace.
6. Build and run commands are wrapped with nsjail.
7. Python 3 and C++ examples execute through nsjail.
8. The workspace is removed before the response returns.

## Plan Check Through Milestone 10

| Milestone | Plan Status | Notes |
|---|---|---|
| Milestone 1 | Done | Go module, executable entrypoint, package skeletons, config defaults, and Makefile targets exist. |
| Milestone 2 | Done | `net/http` server starts, `/healthz` returns JSON HTTP 200, and request logging writes to stdout. |
| Milestone 3 | Done | `/run` request and response models, JSON error shape, body size limit, and JSON decode validation exist. |
| Milestone 4 | Done | Filename, source size, test count, stdin/expected stdout size, flag, and limit validation exist with unit tests. |
| Milestone 5 | Done | Hardcoded `py3` and `cpp` definitions, registry lookup, default filenames, default limits, and unknown-language rejection exist. |
| Milestone 6 | Done | Unique workspaces are created under the jail root, source files are written safely, cleanup happens before return, and path safety is tested. |
| Milestone 7 | Done | Command execution lives behind a runner interface, build and run commands execute locally, output is capped, and `/run` returns JSON results. |
| Milestone 8 | Done | nsjail command construction exists, the default runner routes build and run commands through nsjail, limits are translated, and sandbox startup errors are mapped. |
| Milestone 9 | Done | Status mapping helpers and unit tests now cover build, test, top-level, and internal fallback behavior. |
| Milestone 10 | Done | Docker image builds, container starts, `/healthz` works, and Python 3/C++ `/run` requests return `accepted` through nsjail. |

Later milestones are intentionally not implemented yet: Docker Compose, integration test automation, and final docs.

## Verification

These checks passed:

```sh
make build
make test
make lint
make docker-build
```

Docker smoke checks also passed:

```sh
docker run --privileged --rm -d -p 18080:8080 --name goboxd-stage1-smoke goboxd:stage1

curl -i http://127.0.0.1:18080/healthz

curl -i -X POST http://127.0.0.1:18080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"py3","source":"print(1)","tests":[{"expected_stdout":"1\n"}]}'

curl -i -X POST http://127.0.0.1:18080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"cpp","source":"#include <iostream>\nint main(){ std::cout << 1 << std::endl; }","tests":[{"expected_stdout":"1\n"}]}'

docker stop goboxd-stage1-smoke
```

Observed results:

- `/healthz` returned HTTP 200 with `{"status":"ok"}`.
- Python 3 `/run` returned HTTP 200 with top-level status `accepted`.
- C++ `/run` returned HTTP 200 with top-level status `accepted`.
