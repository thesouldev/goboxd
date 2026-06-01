# syntax=docker/dockerfile:1

FROM debian:bookworm AS nsjail-builder

RUN apt-get update && apt-get install -y --no-install-recommends \
	autoconf \
	bison \
	ca-certificates \
	flex \
	g++ \
	gcc \
	git \
	libnl-route-3-dev \
	libprotobuf-dev \
	libtool \
	make \
	pkg-config \
	protobuf-compiler \
	&& rm -rf /var/lib/apt/lists/*

RUN git clone --depth 1 --branch 3.4 --recurse-submodules --shallow-submodules https://github.com/google/nsjail.git /src/nsjail \
	&& make -C /src/nsjail \
	&& mkdir -p /out \
	&& cp /src/nsjail/nsjail /out/nsjail

FROM golang:1.22-bookworm AS app-builder

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/goboxd ./cmd/goboxd

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
	ca-certificates \
	g++ \
	libnl-route-3-dev \
	libprotobuf-dev \
	python3 \
	&& rm -rf /var/lib/apt/lists/*

COPY --from=nsjail-builder /out/nsjail /usr/local/bin/nsjail
COPY --from=app-builder /out/goboxd /usr/local/bin/goboxd

RUN mkdir -p /tmp/goboxd && chmod 700 /tmp/goboxd

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/goboxd"]
