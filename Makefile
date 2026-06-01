.PHONY: build run test lint fmt vet check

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
