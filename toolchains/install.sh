#!/bin/bash
# Installs the given toolchains, or all toolchains without arguments.
set -euo pipefail
cd "$(dirname "$0")"

packs=("$@")
if [ ${#packs[@]} -eq 0 ]; then
    packs=(*/)
fi

export DEBIAN_FRONTEND=noninteractive
apt-get update
mkdir -p /installed
for pack in "${packs[@]%/}"; do
    echo "Installing $pack"
    if [ ! -f "$pack/language.yaml" ]; then
        echo "unknown toolchain: $pack" >&2
        exit 1
    fi
    bash -euo pipefail -c '. ./helpers.sh; cd "$1"; . ./install.sh' install "$pack"
    mkdir "/installed/$pack"
    cp "$pack/language.yaml" "/installed/$pack/"
done
rm -rf /var/lib/apt/lists/* /var/cache/apt/*
