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
        libnl-route-3-200 libprotobuf32 uidmap \
    && rm -rf /var/lib/apt/lists/*
RUN printf 'root:100000:100000\n' >> /etc/subuid \
    && printf 'root:100000:100000\n' >> /etc/subgid
COPY --from=nsjail-builder /usr/local/bin/nsjail /usr/local/bin/nsjail
RUN go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
COPY scripts/lang_install /tmp/lang_install
RUN chmod +x /tmp/lang_install/*.sh \
    && /tmp/lang_install/python3.sh \
    && /tmp/lang_install/cpp.sh \
    && /tmp/lang_install/c.sh \
    && /tmp/lang_install/java.sh \
    && /tmp/lang_install/node.sh \
    && /tmp/lang_install/bash.sh \
    && /tmp/lang_install/verilog.sh
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/goboxd ./cmd/goboxd

# ---- Runtime image ----
FROM debian:${DEBIAN_VERSION}-slim AS runtime
RUN apt-get update && apt-get install -y --no-install-recommends \
        ca-certificates libnl-route-3-200 libprotobuf32 uidmap \
    && rm -rf /var/lib/apt/lists/*
RUN printf 'root:100000:100000\n' >> /etc/subuid \
    && printf 'root:100000:100000\n' >> /etc/subgid
COPY --from=nsjail-builder /usr/local/bin/nsjail /usr/local/bin/nsjail
COPY --from=builder        /out/goboxd          /usr/local/bin/goboxd
COPY scripts/lang_install /tmp/lang_install
RUN chmod +x /tmp/lang_install/*.sh \
    && /tmp/lang_install/python3.sh \
    && /tmp/lang_install/cpp.sh \
    && /tmp/lang_install/c.sh \
    && /tmp/lang_install/java.sh \
    && /tmp/lang_install/node.sh \
    && /tmp/lang_install/bash.sh \
    && /tmp/lang_install/verilog.sh
RUN mkdir -p /sandbox /sandbox/etc /sandbox/tmp /sandbox/work \
    && cp -a /bin /sandbox/ \
    && cp -a /lib /sandbox/ \
    && cp -a /lib64 /sandbox/ \
    && cp -a /usr /sandbox/
WORKDIR /app
COPY config /app/config
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/goboxd"]
