# syntax=docker/dockerfile:1.7

ARG GO_IMAGE=golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e
ARG LINT_IMAGE=golangci/golangci-lint:v2.16.0@sha256:8e228091f8898f4c47250baee41ec2a45efe3a4e8d34872a3d041b05ce86ff93
ARG DEBIAN_IMAGE=debian:bookworm-slim@sha256:8fc23199a66929a35c183c2592c022cd5a99f07fd512fc0e1b9cee4b7329fe2c

# gVisor stage
FROM ${DEBIAN_IMAGE} AS gvisor
ARG TARGETARCH
ARG GVISOR_VERSION=20261224.0
ARG GVISOR_SHA512_AMD64=844c787f2a6a2aaf1df37a6d079e2316b82d519cfc3ae57b551f15d51f631b401e4b2f12f28ee3ded0388e41bfe386bc279453f57f67a88a62c3af9e211dd3f9
ARG GVISOR_SHA512_ARM64=97a2d3a63f0b5edbc8bce586fde05b835771ec62c298e388ab6963a5510c11b4f56303c73baedbf2cdedb77070a18c1de981f45147a74586d34c9ef5dc2c0e34
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl zstd \
    && rm -rf /var/lib/apt/lists/*
RUN set -eu; \
    case "${TARGETARCH}" in \
        amd64) arch=x86_64;  sum="${GVISOR_SHA512_AMD64}" ;; \
        arm64) arch=aarch64; sum="${GVISOR_SHA512_ARM64}" ;; \
        *) echo "unsupported architecture: ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    curl -fsSL -o /tmp/gvisor.tar.zst \
        "https://storage.googleapis.com/gvisor/releases/release/${GVISOR_VERSION}/${arch}/gvisor.tar.zstd"; \
    echo "${sum}  /tmp/gvisor.tar.zst" | sha512sum -c -; \
    mkdir -p /opt/gvisor; \
    tar --zstd -xf /tmp/gvisor.tar.zst -C /opt/gvisor --no-same-owner; \
    rm -f /tmp/gvisor.tar.zst /opt/gvisor/containerd-shim-runsc-v1

FROM ${LINT_IMAGE} AS lint

# Tools stage
FROM ${GO_IMAGE} AS tools
COPY --from=lint /usr/bin/golangci-lint /usr/local/bin/golangci-lint
WORKDIR /src

# Build stage
FROM ${GO_IMAGE} AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/...

# Additional toolchains: --build-context extra-toolchains=<directory>
FROM scratch AS extra-toolchains

# Rootfs stage: root file system of the sandboxes
FROM ${DEBIAN_IMAGE} AS rootfs
ARG LANGUAGES=""
COPY toolchains /toolchains
COPY --from=extra-toolchains / /toolchains/
RUN /toolchains/install.sh ${LANGUAGES}
COPY --from=build /out/run-submission /usr/local/bin/run-submission

# Image stage: read-only EROFS image of the root file system
FROM ${DEBIAN_IMAGE} AS image
RUN apt-get update && apt-get install -y --no-install-recommends erofs-utils \
    && rm -rf /var/lib/apt/lists/*
COPY --from=rootfs / /rootfs
# /work and /evaluator are mount points.
RUN mv /rootfs/installed /toolchains \
    && rm -rf /rootfs/toolchains \
    && echo "127.0.0.1 localhost sandbox" > /rootfs/etc/hosts \
    && mkdir -p /rootfs/work /rootfs/evaluator \
    && mkfs.erofs -E noinline_data /rootfs.erofs /rootfs

# Runtime stage
FROM ${DEBIAN_IMAGE} AS runtime
RUN apt-get update && apt-get install -y --no-install-recommends tini \
    && rm -rf /var/lib/apt/lists/*
COPY --from=gvisor /opt/gvisor /usr/local/bin
COPY --from=image /toolchains /var/lib/goboxd/toolchains
COPY --from=image /rootfs.erofs /var/lib/goboxd/rootfs.erofs
COPY --from=build /out/goboxd /usr/local/bin/goboxd
EXPOSE 8080 9090
# tini reaps orphaned sandbox processes.
ENTRYPOINT ["tini", "--", "goboxd"]
