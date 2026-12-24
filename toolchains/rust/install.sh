# rustc uses gcc as the linker.
apt_install gcc libc6-dev xz-utils
machine=$(by_arch x86_64 aarch64)-unknown-linux-gnu
release=https://static.rust-lang.org/dist/2026-11-27
install_component() {
    fetch "$release/$1-1.100.1-$machine.tar.xz" "$2" /tmp/rust.tar.xz
    mkdir /tmp/rust
    tar -xf /tmp/rust.tar.xz -C /tmp/rust --strip-components=1
    /tmp/rust/install.sh --prefix=/usr/local --disable-ldconfig > /dev/null
    rm -rf /tmp/rust /tmp/rust.tar.xz
}
install_component rustc "$(by_arch \
    e8e8f0a79da23a7526aea34f2da59e96ea8f51e4ef5e5a3831f71f41e63a495e \
    1c195c642704e29d908f784e4df6b3fd90bc792f8ac8a1b222b1dfa36c8f9e40)"
install_component rust-std "$(by_arch \
    27c6ff8ce7d6a968dc98c74e0c214a92a1e7b61d7c2b027189040bc649a4bdc1 \
    0d3133492cb063e54073458f05dc59d7ec05a944f6942f47854b6aef74b6ec26)"
rm -rf /usr/local/share/doc/rust
