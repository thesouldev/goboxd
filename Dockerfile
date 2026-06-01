# --- Stage 1: Build the Go binary ---
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod ./
# If you add external dependencies later, you'll need: RUN go mod download
COPY main.go .
RUN CGO_ENABLED=0 GOOS=linux go build -o goboxd .

# --- Stage 2: Final Runtime Image ---
FROM ubuntu:24.04
WORKDIR /app

# Install Python and C++ compilers inside the container
ENV DEBIAN_FRONTEND=noninteractive
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    python3-minimal \
    g++ \
    && rm -rf /var/lib/apt/lists/*

# Copy the compiled binary from Stage 1
COPY --from=builder /app/goboxd .

EXPOSE 8080
CMD ["./goboxd"]