.PHONY: build run test integration lint bench load fuzz

COMPOSE ?= docker compose
TOOLS   := $(COMPOSE) --profile tools run --rm tools

# SYS_CHROOT and DAC_OVERRIDE are only required for native execution and cleanup.
BENCH_CAPS := SYS_ADMIN SETUID SETGID SETFCAP CHOWN SYS_CHROOT DAC_OVERRIDE

build:
	$(COMPOSE) build goboxd

run:
	$(COMPOSE) up goboxd

test:
	$(TOOLS) go test -race ./...

integration:
	$(COMPOSE) up -d --build goboxd
	$(TOOLS) go test -count=1 -tags=integration ./tests/...; status=$$?; \
		[ $$status -eq 0 ] || $(COMPOSE) logs goboxd; \
		$(COMPOSE) down; exit $$status

load:
	$(COMPOSE) up -d --build goboxd
	$(TOOLS) go run ./tests/load $(ARGS); status=$$?; \
		$(COMPOSE) down; exit $$status

fuzz:
	$(TOOLS) go test -run '^$$' -fuzz FuzzRequests -fuzztime 30s ./internal/api

lint:
	$(TOOLS) golangci-lint run ./...

bench: build
	docker build -t goboxd-bench:dev -f tests/bench/Dockerfile .
	docker run --rm --cpus 4 --cap-drop ALL $(addprefix --cap-add ,$(BENCH_CAPS)) \
		--security-opt seccomp=unconfined --security-opt apparmor=unconfined \
		--security-opt writable-cgroups=true \
		goboxd-bench:dev $(ARGS)
