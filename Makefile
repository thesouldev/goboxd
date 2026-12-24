.PHONY: build run test integration lint

COMPOSE ?= docker compose
TOOLS   := $(COMPOSE) --profile tools run --rm tools

build:
	$(COMPOSE) build goboxd

run:
	$(COMPOSE) up goboxd

test:
	$(TOOLS) go test -race ./...

integration:
	$(COMPOSE) up -d --build goboxd
	$(TOOLS) go test -count=1 -tags=integration ./tests/...; status=$$?; \
		$(COMPOSE) down; exit $$status

lint:
	$(TOOLS) golangci-lint run ./...
