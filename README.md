# goboxd

Secure Go HTTP sandbox for executing untrusted code.

## Supported Languages

* Python 3
* C++

## Features

* YAML-driven language registry
* Request validation
* Request size limits
* Output truncation
* Workspace isolation using UUID-based temporary directories
* Automatic workspace cleanup
* Health and readiness endpoints
* Language discovery endpoint

## Endpoints

### GET /healthz

Returns:

```json
ok
```

### GET /readyz

Checks:

* python3 availability
* g++ availability
* language registry loading

### GET /info

Returns supported languages and service metadata.

### POST /run

Runs submitted source code against supplied test cases.

## Run

```bash
go run cmd/goboxd/main.go
```

## Tests

```bash
go test ./...
```

## Security Fixes

* Request size limits
* Output truncation
* Workspace cleanup
* UUID workspace isolation
* Filesystem APIs instead of shell commands

## Future Work

* Full NSJail integration
* Queue-backed execution
* Multi-language expansion
* Containerized deployment
