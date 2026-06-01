.PHONY: build run test integration load docker-build docker-run lint clean

BINARY := bin/goboxd
GO_CACHE := $(CURDIR)/.cache/go-build
IMAGE ?= goboxd:stage1
HOST_PORT ?= 8080
CONTAINER_PORT ?= 8080

build:
	GOCACHE=$(GO_CACHE) go build -o $(BINARY) ./cmd/goboxd

run:
	GOCACHE=$(GO_CACHE) go run ./cmd/goboxd

test:
	GOCACHE=$(GO_CACHE) go test ./...

integration:
	@echo "Starting goboxd service for integration tests..."
	@docker compose up --build -d
	@sleep 5
	@echo "Running integration tests..."
	@go test ./tests/integration/... -v || (docker compose down && exit 1)
	@docker compose down

docker-build:
	docker build -t $(IMAGE) .

docker-run:
	docker run --privileged --rm -p $(HOST_PORT):$(CONTAINER_PORT) $(IMAGE)

lint:
	GOCACHE=$(GO_CACHE) go vet ./...

load:
	@echo "Load test: sending 10 concurrent py3 hello-world requests"
	@command -v hey >/dev/null 2>&1 && \
		hey -n 100 -c 10 -m POST \
			-H 'Content-Type: application/json' \
			-d '{"language":"py3","source":"print(1)","tests":[{"expected_stdout":"1\n"}]}' \
			http://localhost:$(HOST_PORT)/run || \
		echo "Install hey: go install github.com/rakyll/hey@latest"

clean:
	rm -rf bin .cache
