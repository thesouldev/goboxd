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
