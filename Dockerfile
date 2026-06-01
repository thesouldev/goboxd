# Stage 1: Build nsjail from source
FROM ubuntu:22.04 AS nsjail-builder

RUN apt-get update && apt-get install -y \
    git \
    build-essential \
    pkg-config \
    libprotobuf-dev \
    protobuf-compiler \
    libnl-3-dev \
    libnl-route-3-dev \
    && rm -rf /var/lib/apt/lists/*

RUN git clone --branch 3.4 --depth 1 https://github.com/google/nsjail.git /nsjail
WORKDIR /nsjail
RUN make

# Stage 2: Build Go binary
FROM golang:1.22 AS go-builder

WORKDIR /app
COPY go.mod ./
RUN go mod download || true
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build \
    -ldflags="-X main.version=0.1.0 -X main.commit=$(git rev-parse HEAD 2>/dev/null || echo unknown)" \
    -o goboxd .

# Stage 3: Runtime
FROM ubuntu:22.04

RUN apt-get update && apt-get install -y \
    # nsjail runtime deps
    libprotobuf23 \
    libnl-3-200 \
    libnl-route-3-200 \
    # Language toolchains
    python3 \
    nodejs \
    npm \
    g++ \
    gcc \
    openjdk-17-jdk \
    iverilog \
    rustc \
    cargo \
    golang-go \
    ruby \
    # Utilities
    coreutils \
    && rm -rf /var/lib/apt/lists/*

# Install Kotlin
RUN apt-get update && apt-get install -y wget unzip && \
    wget -q https://github.com/JetBrains/kotlin/releases/download/v1.9.22/kotlin-compiler-1.9.22.zip -O /tmp/kotlin.zip && \
    unzip -q /tmp/kotlin.zip -d /opt && \
    ln -s /opt/kotlinc/bin/kotlinc /usr/bin/kotlinc && \
    rm /tmp/kotlin.zip && \
    rm -rf /var/lib/apt/lists/*

# Copy nsjail binary
COPY --from=nsjail-builder /nsjail/nsjail /usr/bin/nsjail

# Copy goboxd binary
COPY --from=go-builder /app/goboxd /app/goboxd

# Copy config
COPY --from=go-builder /app/config /app/config

# Create jail base directory
RUN mkdir -p /tmp/goboxd_jails

WORKDIR /app
EXPOSE 8080

ENTRYPOINT ["./goboxd"]
