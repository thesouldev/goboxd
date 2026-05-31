# Observability Architecture

`goboxd` provides production-grade observability via embedded Prometheus metrics. The following diagram illustrates how telemetry is collected and exposed.

```mermaid
graph LR
    subgraph goboxd Server
        API[API Handlers]
        WorkerPool[Worker Pool]
        Queue[Job Queue]
        MetricsRegistry[Prometheus Registry]
        
        API -- Latency & Count --> MetricsRegistry
        WorkerPool -- Execution Time --> MetricsRegistry
        Queue -- Queue Depth --> MetricsRegistry
        WorkerPool -- Job Outcomes --> MetricsRegistry
    end
    
    PrometheusScraper["📊 Prometheus Server"]
    Grafana["📈 Grafana Dashboard"]
    
    PrometheusScraper -- "GET /metrics" --> MetricsRegistry
    Grafana -- "PromQL queries" --> PrometheusScraper
```

## Tracked Metrics
- `goboxd_jobs_total`: Counter for total jobs processed, labeled by language.
- `goboxd_active_workers`: Gauge for currently running workers.
- `goboxd_job_status_total`: Counter for job outcomes (e.g., `accepted`, `wrong_output`, `runtime_error`, `build_failed`).
- `goboxd_compile_time_ms`: Histogram of compilation duration.
- `goboxd_execution_time_ms`: Histogram of runtime execution duration.
