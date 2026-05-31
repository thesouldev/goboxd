build:
	go build -o bin/server ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

lint:
	go vet ./...

build-sandbox:
	docker build -t goboxd-sandbox -f docker/sandbox.Dockerfile .

docker-up:
	docker compose up --build

benchmark:
	powershell -File ./scripts/benchmark.ps1 -Concurrency 25 -Language py3