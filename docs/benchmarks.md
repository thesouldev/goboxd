# Benchmarks

Benchmark on the same Docker host and keep the configured concurrency, CPU allocation, image tag, and request payload in the report. At a minimum record:

- `/healthz` median and p95 latency.
- Python and compiled-language execution median and p95 duration.
- Throughput at `GOBOXD_MAX_CONCURRENT=1`, `2`, and `4`.
- Behaviour under a deliberately slow request: accepted work, `429` rate, and recovery time.
- Memory use and output truncation behaviour.

Example baseline command after the service is running:

```sh
for i in $(seq 1 20); do
  curl -s -o /dev/null -w '%{time_total}\n' \
    -X POST http://localhost:8080/v1/execute \
    -H 'Content-Type: application/json' \
    --data '{"language":"python3","files":[{"name":"main.py","content":"print(1)"}]}'
done
```

Do not compare benchmark numbers across different Docker Desktop resource allocations or different host operating systems.
