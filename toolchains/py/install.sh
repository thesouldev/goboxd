# Debian no longer packages Python 2. It is end-of-life and included for legacy
# programs only.
apt_install gcc make libc6-dev zlib1g-dev xz-utils
fetch https://www.python.org/ftp/python/2.7.18/Python-2.7.18.tar.xz \
    b62c0e7937551d0cc02b8fd5cb0f544f9405bafc9a54d3808ed4594812edef43 /tmp/python2.tar.xz
mkdir /tmp/python2
tar -xf /tmp/python2.tar.xz -C /tmp/python2 --strip-components=1
(
    cd /tmp/python2
    ./configure --without-ensurepip > /dev/null
    make -s -j"$(nproc)" > /dev/null
    make -s altinstall > /dev/null
)
rm -rf /tmp/python2 /tmp/python2.tar.xz /usr/local/lib/python2.7/test
