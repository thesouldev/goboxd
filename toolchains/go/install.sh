apt_install ca-certificates curl
sum=$(by_arch \
    174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91 \
    6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb)
fetch "https://go.dev/dl/go1.27.5.linux-$(by_arch amd64 arm64).tar.gz" "$sum" /tmp/go.tar.gz
tar -xzf /tmp/go.tar.gz -C /opt --no-same-owner
ln -sf /opt/go/bin/go /usr/local/bin/go
# Precompiled standard library, shared by all sandboxes.
GOCACHE=/opt/go-cache CGO_ENABLED=0 go build std
chmod -R a+rwX /opt/go-cache
rm -rf /tmp/go.tar.gz /opt/go/test /opt/go/api /opt/go/doc
