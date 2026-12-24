apt_install xz-utils
sum=$(by_arch \
    382e7f8a496c242fcfa2063d23d7904cb5b0629a6cb059e26548f047511e41ae \
    47740c479c839dec174bfffccda8207540211c4d33031759fa168472f2fa6420)
fetch "https://nodejs.org/dist/v26.15.1/node-v26.15.1-linux-$(by_arch x64 arm64).tar.xz" "$sum" /tmp/node.tar.xz
mkdir -p /opt/node
tar -xf /tmp/node.tar.xz -C /opt/node --strip-components=1 --no-same-owner
ln -sf /opt/node/bin/node /usr/local/bin/node
rm -rf /tmp/node.tar.xz /opt/node/include
