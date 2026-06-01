.PHONY: build run test integration load lint clean

build:
	docker build -t goboxd .

run:
	docker-compose up

test:
	go test ./... -v -count=1

integration:
	docker-compose up -d
	@sleep 3
	@echo "Running integration tests..."
	@curl -s http://localhost:8080/healthz | jq .
	@curl -s -X POST http://localhost:8080/run \
		-H "Content-Type: application/json" \
		-d '{"language":"py3","source":"print(\"hello\")","tests":[{"stdin":"","expected_stdout":"hello\n"}]}' | jq .
	docker-compose down

load:
	@echo "Load test at 1 concurrent client..."
	hey -n 100 -c 1 -m POST -H "Content-Type: application/json" \
		-d '{"language":"py3","source":"print(\"hello\")","tests":[{"stdin":"","expected_stdout":"hello\n"}]}' \
		http://localhost:8080/run
	@echo "Load test at 10 concurrent clients..."
	hey -n 200 -c 10 -m POST -H "Content-Type: application/json" \
		-d '{"language":"py3","source":"print(\"hello\")","tests":[{"stdin":"","expected_stdout":"hello\n"}]}' \
		http://localhost:8080/run
	@echo "Load test at 50 concurrent clients..."
	hey -n 500 -c 50 -m POST -H "Content-Type: application/json" \
		-d '{"language":"py3","source":"print(\"hello\")","tests":[{"stdin":"","expected_stdout":"hello\n"}]}' \
		http://localhost:8080/run
	@echo "Load test at 100 concurrent clients..."
	hey -n 1000 -c 100 -m POST -H "Content-Type: application/json" \
		-d '{"language":"py3","source":"print(\"hello\")","tests":[{"stdin":"","expected_stdout":"hello\n"}]}' \
		http://localhost:8080/run

lint:
	go vet ./...
	@which staticcheck > /dev/null 2>&1 && staticcheck ./... || echo "staticcheck not installed, skipping"

clean:
	docker-compose down -v
	rm -rf /tmp/goboxd_jails
