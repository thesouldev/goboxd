FROM golang:1.22 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o goboxd ./cmd/goboxd

FROM ubuntu:22.04

RUN apt-get update && apt-get install -y \
    python3 \
    g++ \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /app/goboxd .
COPY --from=builder /app/configs ./configs

EXPOSE 8080

CMD ["./goboxd"]
