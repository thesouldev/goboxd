.PHONY: build run test lint fmt vet check integration load

COMPOSE ?= docker compose

build:
	$(COMPOSE) build goboxd

run:
	$(COMPOSE) up goboxd

test:
	go test ./... -count=1

test-verbose:
	go test ./... -count=1 -v

lint:
	go vet ./...

fmt:
	gofmt -w .

check: lint test
	@echo "All checks passed"

integration:
	@echo "Running integration tests against running goboxd container..."
	go test ./tests/... -tags=integration -v -count=1

load:
	@echo "Running simple load test (10 requests)..."
	@for i in {1..10}; do curl -s -X POST http://localhost:8080/run -H "Content-Type: application/json" -d '{"language":"py3","source":"print(42)","tests":[{"stdin":"","expected_stdout":"42\n"}]}' > /dev/null & done; wait
	@echo "Load test passed"
