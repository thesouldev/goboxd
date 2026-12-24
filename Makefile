.PHONY: build run test integration lint bench

COMPOSE ?= docker compose
TOOLS   := $(COMPOSE) --profile tools run --rm tools

# The first five are for gVisor. The rest are for the no-sandbox comparison and cleanup.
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
		$(COMPOSE) down; exit $$status

lint:
	$(TOOLS) golangci-lint run ./...

bench: build
	docker build -t goboxd-bench:dev -f tests/bench/Dockerfile .
	docker run --rm --cpus 4 --cap-drop ALL $(addprefix --cap-add ,$(BENCH_CAPS)) \
		--security-opt seccomp=unconfined --security-opt writable-cgroups=true \
		goboxd-bench:dev $(ARGS)
