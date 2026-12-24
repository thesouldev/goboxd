# Functions available to every install.sh.

apt_install() {
    apt-get install -y --no-install-recommends "$@"
}
