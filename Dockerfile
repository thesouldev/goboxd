FROM golang:1.26-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod ./
COPY go.sum ./

RUN go mod download

COPY . .

RUN go build -o goboxd ./cmd/server

# -----------------------------
# Runtime Image
# -----------------------------

FROM alpine:latest

WORKDIR /app

RUN apk add --no-cache \
    docker-cli \
    bash \
    wget \
    curl
    
COPY --from=builder /app/goboxd .

COPY configs ./configs

EXPOSE 8080

CMD ["./goboxd"]