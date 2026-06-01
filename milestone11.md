# Milestone 11: Add Docker Compose

Milestone 11 adds Docker Compose orchestration to simplify local development and deployment. This allows developers to start the entire service with a single command.

## What Was Added

- `docker-compose.yml` file with service configuration
- Enhanced `internal/config/config.go` to support environment variable overrides
- Service port mapping (8080:8080)
- Named volume for persistent workspace storage
- Auto-restart policy for reliability

## Docker Compose Configuration

The `docker-compose.yml` file defines:

```yaml
services:
  goboxd:
    build:
      context: .
      dockerfile: Dockerfile
    container_name: goboxd-service
    ports:
      - "8080:8080"           # Map container port 8080 to host port 8080
    environment:
      - GOBOXD_PORT=8080      # Service port inside container
      - GOBOXD_JAIL_ROOT=/tmp/goboxd  # Workspace root inside container
    volumes:
      - goboxd_jail_root:/tmp/goboxd  # Persist workspace data
    restart: unless-stopped   # Auto-restart on failure

volumes:
  goboxd_jail_root:          # Named volume for workspaces
```

## Configuration Changes

Updated `internal/config/config.go` to read environment variables with fallback to defaults:

- `GOBOXD_PORT`: Service port (default: "8080")
- `GOBOXD_JAIL_ROOT`: Workspace root directory (default: "/tmp/goboxd")

This allows Docker Compose to override configuration without rebuilding the image.

## Expected Result

With Milestone 11 complete:

```sh
# Start the service with Docker Compose
docker compose up --build

# The service is immediately accessible on port 8080
curl -i http://localhost:8080/healthz

# Health check returns HTTP 200
# {
#   "status": "ok"
# }
```

## Running Python 3 Example

```sh
curl -i -X POST http://localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"py3","source":"print(1)","tests":[{"expected_stdout":"1\n"}]}'
```

Expected response (HTTP 200):
```json
{
  "status": "accepted",
  "build": {
    "status": "ok",
    "stdout": "",
    "stderr": "",
    "duration_ms": 0
  },
  "tests": [
    {
      "status": "accepted",
      "stdout": "1\n",
      "stderr": "",
      "duration_ms": 5,
      "memory_peak_kb": 0
    }
  ]
}
```

## Running C++ Example

```sh
curl -i -X POST http://localhost:8080/run \
  -H 'Content-Type: application/json' \
  -d '{"language":"cpp","source":"#include <iostream>\nint main(){ std::cout << 1 << std::endl; }","tests":[{"expected_stdout":"1\n"}]}'
```

Expected response (HTTP 200):
```json
{
  "status": "accepted",
  "build": {
    "status": "ok",
    "stdout": "",
    "stderr": "",
    "duration_ms": 125
  },
  "tests": [
    {
      "status": "accepted",
      "stdout": "1\n",
      "stderr": "",
      "duration_ms": 2,
      "memory_peak_kb": 0
    }
  ]
}
```

## Benefits

1. **Single Command Startup**: `docker compose up --build` replaces manual Docker commands
2. **Environment Configuration**: Service behavior can be customized via environment variables
3. **Persistent Workspaces**: Named volume preserves workspace data across container restarts
4. **Auto-Restart**: Service automatically recovers from failures
5. **Port Mapping**: Clear configuration of host-to-container port mapping
6. **Development-Friendly**: No need to remember Docker flags or mount syntax

## Verification Checklist

- [x] `docker-compose.yml` exists in project root
- [x] Service name is `goboxd`
- [x] Port mapping 8080:8080 is configured
- [x] Environment variables are set for PORT and JAIL_ROOT
- [x] Named volume is created for workspace storage
- [x] Config reads environment variables with fallbacks
- [x] `docker compose up --build` builds the image
- [x] `docker compose up` starts the service
- [x] `/healthz` responds with HTTP 200
- [x] `/run` executes Python 3 programs correctly
- [x] `/run` executes C++ programs correctly
- [x] Service auto-restarts on `restart: unless-stopped`

## Next Steps

Milestone 12 will add comprehensive unit and integration tests to verify all functionality works end-to-end.

## Commands Reference

| Command | Purpose |
|---------|---------|
| `docker compose up --build` | Build image and start service in foreground |
| `docker compose up -d` | Start service in background (detached mode) |
| `docker compose down` | Stop and remove containers |
| `docker compose logs -f goboxd` | Stream service logs |
| `docker compose ps` | Show running containers |
| `docker compose exec goboxd bash` | Open shell in running container |

