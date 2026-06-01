# goboxd

> A secure Go HTTP service for executing untrusted code inside isolated sandboxes.

[![Go Version](https://img.shields.io/badge/Go-1.24-blue)]()
[![License](https://img.shields.io/badge/License-GPLv3-green)]()

---

## Features

- Secure code execution
- Isolated workspaces
- Python 3 support
- C++ support
- YAML language registry
- Request validation
- Health monitoring
- Automatic cleanup
- Language discovery API
- Unit tested

---

## Architecture

```text
                +-------------+
                | HTTP Client |
                +------+------+
                       |
                       v
                +------+------+
                |   API Layer |
                +------+------+
                       |
                       v
              +--------+--------+
              | Request Validation |
              +--------+--------+
                       |
                       v
                +------+------+
                | Sandbox Manager |
                +------+------+
                       |
           +-----------+-----------+
           |                       |
           v                       v
    Python Runner          C++ Runner
           |                       |
           +-----------+-----------+
                       |
                       v
                 Execution Result
Supported Languages
Language	Type
Python 3	Interpreted
C++	Compiled
API Endpoints
Health Check
GET /healthz

Response:

{
  "status": "ok"
}
Readiness Check
GET /readyz

Checks:

python3
g++
language registry
Language Registry
GET /info

Returns supported language metadata.

Run Code
POST /run

Example:

{
  "language": "python",
  "source": "print('hello world')"
}

Response:

{
  "stdout": "hello world\n",
  "stderr": "",
  "success": true
}
Security
Implemented
UUID workspace isolation
Request size limits
Output truncation
Automatic cleanup
Filesystem sandboxing
Planned
NSJail integration
CPU limits
Memory limits
Network isolation
Execution timeout enforcement
Running Locally
Clone
git clone https://github.com/yourusername/goboxd.git
cd goboxd
Start Server
go run cmd/goboxd/main.go
Run Tests
go test ./...
Project Structure
goboxd/
├── cmd/
│   └── goboxd/
│       └── main.go
│
├── internal/
│   ├── api/
│   ├── config/
│   ├── runner/
│   ├── sandbox/
│   └── security/
│
├── tests/
├── docs/
└── README.md
Current Status
Stage 1 Prototype

Implemented:

Python execution
C++ execution
Language registry
Request validation
Workspace isolation
Health checks
Readiness checks
Automated cleanup

Status:

✅ All tests passing

Roadmap
Stage 2
NSJail integration
Bounded worker pool
Concurrency limits
Resource limits
Stage 3
Docker deployment
Kubernetes support
Redis-backed job queue
Metrics and observability
Stage 4
Multi-language support
Java
JavaScript
Rust
Go
Benchmark Goals
Metric	Target
Startup Time	<100ms
Execution Time	<1s
Memory Usage	<128MB
Concurrent Jobs	100+
License

GPL v3


---

### To make it look even more FAANG-level

Add:

- Architecture diagram (Mermaid)
- Sequence diagram for `/run`
- Request/Response examples
- Security model section
- Benchmark section
- CI/CD badges
- Coverage badge
- Docker badge
- Demo GIF

Example:

````md
## Execution Flow

```mermaid
sequenceDiagram
Client->>API: POST /run
API->>Validator: Validate Request
Validator->>Sandbox: Create Workspace
Sandbox->>Runner: Execute Code
Runner-->>Sandbox: Output
Sandbox-->>API: Result
API-->>Client: Response
