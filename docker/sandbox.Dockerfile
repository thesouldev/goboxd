FROM ubuntu:24.04

RUN apt-get update && apt-get install -y \
    python3 \
    nodejs \
    npm \
    gcc \
    g++ \
    curl \
    git \
    make \
    pkg-config \
    flex \
    bison \
    protobuf-compiler \
    libprotobuf-dev \
    libnl-route-3-dev \
    libnl-3-dev \
    libcap-dev \
    libseccomp-dev \
    && rm -rf /var/lib/apt/lists/*

# Install nsjail
RUN git clone https://github.com/google/nsjail.git /tmp/nsjail \
    && cd /tmp/nsjail \
    && make \
    && cp nsjail /usr/local/bin/nsjail \
    && rm -rf /tmp/nsjail

WORKDIR /workspace