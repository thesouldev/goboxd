FROM debian:bookworm-slim AS rootfs
RUN apt-get update && apt-get install -y --no-install-recommends \
        gcc libc6-dev openjdk-17-jdk-headless postgresql postgresql-common \
        python3 python3-flask \
    && rm -rf /var/lib/apt/lists/* \
    && mkdir -p /work
COPY tests/bench/hosts /etc/hosts.sandbox

FROM debian:bookworm-slim AS image
RUN apt-get update && apt-get install -y --no-install-recommends erofs-utils \
    && rm -rf /var/lib/apt/lists/*
COPY --from=rootfs / /rootfs
RUN mv /rootfs/etc/hosts.sandbox /rootfs/etc/hosts \
    && mkfs.erofs -E noinline_data /rootfs.erofs /rootfs

FROM golang:1.27.5-bookworm AS build
WORKDIR /src
COPY go.mod ./
COPY tests/bench ./tests/bench
RUN CGO_ENABLED=0 go build -o /out/bench ./tests/bench

FROM goboxd:dev
COPY --from=image /rootfs /rootfs
COPY --from=image /rootfs.erofs /rootfs.erofs
COPY tests/bench/programs /programs
COPY --from=build /out/bench /usr/local/bin/bench
ENTRYPOINT ["/usr/local/bin/bench"]
