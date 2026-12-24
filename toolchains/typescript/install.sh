. ../javascript/install.sh
modules=/usr/local/lib/node_modules
npm_package() {
    fetch "https://registry.npmjs.org/$1" "$2" /tmp/package.tgz
    mkdir -p "$modules/$3"
    tar -xzf /tmp/package.tgz -C "$modules/$3" --strip-components=1 --no-same-owner
    rm /tmp/package.tgz
}
cpu=$(by_arch x64 arm64)
npm_package "@typescript/typescript-linux-$cpu/-/typescript-linux-$cpu-7.1.2.tgz" "$(by_arch \
    aebf2043dea481bfe914e5c5243c3cd988ab3b390a412340de0f96583938e866 \
    4a04ab4ee5df406b2de7fa09e8c32bdb6992d759cb7d646e176e19bbd8f2d7ea)" typescript
npm_package @types/node/-/node-26.6.12.tgz 6f95258fb2191ed1bd8b5c4e5408e90493e21d33458e14223328612bb2dd7cc2 @types/node
npm_package undici-types/-/undici-types-8.9.0.tgz 3a587851ccbf1021b20eac8a38eb819d7e2a1ab77aa477cb24cae5473a3e78c6 undici-types
ln -sf "$modules/typescript/lib/tsc" /usr/local/bin/tsc
