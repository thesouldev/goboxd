# syntax=docker/dockerfile:1.7

ARG GO_VERSION=1.23
ARG DEBIAN_VERSION=bookworm
ARG NSJAIL_VERSION=3.4

# ---- Build nsjail from source ----
FROM debian:${DEBIAN_VERSION}-slim AS nsjail-builder
ARG NSJAIL_VERSION
RUN apt-get update && apt-get install -y --no-install-recommends \
        autoconf bison ca-certificates flex g++ gcc git libnl-route-3-dev \
        libprotobuf-dev libtool make pkg-config protobuf-compiler \
    && rm -rf /var/lib/apt/lists/*
RUN git clone --depth 1 --branch ${NSJAIL_VERSION} https://github.com/google/nsjail.git /src/nsjail \
    && make -C /src/nsjail \
    && install -m 0755 /src/nsjail/nsjail /usr/local/bin/nsjail

# ---- Builder / dev image (Go + linters + nsjail) ----
FROM golang:${GO_VERSION}-${DEBIAN_VERSION} AS builder
RUN apt-get update && apt-get install -y --no-install-recommends \
        libnl-route-3-200 libprotobuf32 \
    && rm -rf /var/lib/apt/lists/*
COPY --from=nsjail-builder /usr/local/bin/nsjail /usr/local/bin/nsjail
RUN go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath \
        -ldflags="-s -w" \
        -o /out/goboxd ./cmd/goboxd

# ---- Runtime image ----
FROM debian:${DEBIAN_VERSION}-slim AS runtime

# nsjail runtime dependencies
RUN apt-get update && apt-get install -y --no-install-recommends \
        ca-certificates libnl-route-3-200 libprotobuf32 \
    && rm -rf /var/lib/apt/lists/*

# Language runtimes — all 7 in-scope languages + bonus
RUN apt-get update && apt-get install -y --no-install-recommends \
        # C + C++
        gcc g++ \
        # Java (JDK includes javac + java)
        default-jdk \
        # Python 3
        python3 \
        # Bash (already installed, but make explicit)
        bash \
        # Node.js
        nodejs \
        # Verilog (iverilog + vvp)
        iverilog \
        # Ruby (bonus language)
        ruby \
    && rm -rf /var/lib/apt/lists/*

# Rust toolchain (bonus language — installed via rustup for version pinning)
RUN apt-get update && apt-get install -y --no-install-recommends curl && \
    curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | \
        sh -s -- -y --default-toolchain stable --profile minimal && \
    ln -sf /root/.cargo/bin/rustc /usr/bin/rustc && \
    rm -rf /var/lib/apt/lists/*

# Binaries
COPY --from=nsjail-builder /usr/local/bin/nsjail /usr/local/bin/nsjail
COPY --from=builder        /out/goboxd          /usr/local/bin/goboxd

# Languages config
RUN mkdir -p /etc/goboxd
COPY languages/languages.yaml /etc/goboxd/languages.yaml

# Jail directory
RUN mkdir -p /tmp/goboxd-jails && chmod 1777 /tmp/goboxd-jails

EXPOSE 8080

ENV GOBOXD_LANGUAGES_FILE=/etc/goboxd/languages.yaml \
    GOBOXD_NSJAIL_PATH=/usr/local/bin/nsjail \
    GOBOXD_JAIL_DIR=/tmp/goboxd-jails \
    GOBOXD_LOG_FORMAT=json \
    GOBOXD_MAX_CONCURRENT_JOBS=4

ENTRYPOINT ["/usr/local/bin/goboxd"]
