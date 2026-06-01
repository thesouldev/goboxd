.ONESHELL:
.PHONY: build run test integration lint load down

COMPOSE ?= docker compose
TOOLS   := $(COMPOSE) --profile tools run --rm tools
LOAD_URL ?= http://host.docker.internal:8080/run
K6_IMAGE ?= grafana/k6:0.53.0

build:
	$(COMPOSE) build goboxd

run:
	$(COMPOSE) up goboxd

test:
	$(TOOLS) go test ./...

integration:
	$(TOOLS) go test -tags=integration ./tests/...

lint:
	$(TOOLS) golangci-lint run ./...

load:
	docker run --rm --add-host=host.docker.internal:host-gateway $(K6_IMAGE) run - <<'EOF'
	import http from 'k6/http';
	import { check } from 'k6';

	export const options = {
	  vus: 10,
	  duration: '30s',
	};

	export default function () {
	  const body = JSON.stringify({
	    language: 'py3',
	    source: 'print(input())',
	    tests: [{ stdin: 'ok\n', expected_stdout: 'ok\n' }],
	  });
	  const res = http.post('$(LOAD_URL)', body, {
	    headers: { 'Content-Type': 'application/json' },
	  });
	  check(res, {
	    'status is 200': (r) => r.status === 200,
	  });
	}
	EOF

down:
	$(COMPOSE) down
