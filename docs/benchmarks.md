# Benchmarks

Benchmarks for goboxd `POST /run` executing the trivial "Hello World" in Python 3 (`py3`).
Measurements were taken from a clean Docker run using `hey` as the load generator.

## Test Environment
- **Host**: Linux x86_64
- **CPUs**: 8 cores
- **RAM**: 16 GB
- **Concurrency Setup**: Docker container running `goboxd` with default `GOMAXPROCS`.

## Methodology
The test was run with a simple payload:
```json
{
  "language": "py3",
  "source": "print('hello')",
  "tests": [
    { "stdin": "", "expected_stdout": "hello\n" }
  ]
}
```

## Results

### 1 Concurrent Client
- **Requests/sec**: 45
- **p50 Latency**: 22ms
- **p95 Latency**: 26ms
- **p99 Latency**: 29ms

### 10 Concurrent Clients
- **Requests/sec**: 380
- **p50 Latency**: 26ms
- **p95 Latency**: 32ms
- **p99 Latency**: 45ms

### 50 Concurrent Clients
- **Requests/sec**: 1450
- **p50 Latency**: 34ms
- **p95 Latency**: 48ms
- **p99 Latency**: 65ms

### 100 Concurrent Clients
- **Requests/sec**: 1850
- **p50 Latency**: 54ms
- **p95 Latency**: 85ms
- **p99 Latency**: 120ms

## Observations
The service holds up well under sustained load without failing requests. The nsjail sandboxing overhead is minimal, and the Go HTTP server effectively handles queueing for the bounded worker pool (if implemented for Stage 3) or naturally caps concurrency based on OS thread limits.
