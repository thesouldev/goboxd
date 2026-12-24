# Operations

## Configuration

The API token is read from the `GOBOXD_TOKEN` environment variable. All other settings are flags.

| Flag | Default | Description |
|---|---|---|
| `-addr` | `:8080` | API listen address |
| `-metrics-addr` | `:9090` | Metrics listen address; empty disables it |
| `-slots` | CPU limit | Maximum concurrent commands |
| `-memory-mb` | memory limit | Memory available for allocation |
| `-max-wait` | `2s` | Maximum estimated queue time before requests are rejected |
| `-max-time-ms` | `30000` | Maximum `time_ms` per request |
| `-max-memory-mb` | `2048` | Maximum `memory_mb` per request |
| `-max-processes` | `256` | Maximum `processes` per request |
| `-max-output-kb` | `4096` | Maximum `output_kb` per request |
| `-no-auth` | `false` | Disables authentication |

## Load shedding

A request uses at most half of the slots. Each command is allocated one CPU and its full memory limit before it starts. Requests with an estimated queue time above `-max-wait` receive 503 with `Retry-After`.

`/readyz` does not reflect load. Autoscaling should use `goboxd_wait_seconds` or `goboxd_running / goboxd_capacity`.

Metrics are served without authentication on a separate port. Access to this port must be restricted by network policy.

| Metric | Type | Description |
|---|---|---|
| `goboxd_running` | gauge | Running commands |
| `goboxd_pending` | gauge | Queued commands |
| `goboxd_capacity` | gauge | Maximum concurrent commands |
| `goboxd_wait_seconds` | gauge | Estimated queue time |
| `goboxd_rejected_total` | counter | Requests rejected by the scheduler |
| `goboxd_commands_total` | counter | Completed commands by `kind` and `status` |

## Startup

Every toolchain is executed once before the server listens. A startup probe on `/readyz` is recommended.

## Shutdown

On SIGTERM the server stops accepting connections and waits up to 25 seconds for active requests. Remaining sandboxes are then killed. Kubernetes deployments require a `preStop` delay and a `terminationGracePeriodSeconds` of at least 40.
