# Functions available to every install.sh.

apt_install() {
    apt-get install -y --no-install-recommends "$@"
}

# by_arch AMD64_VALUE ARM64_VALUE prints the value for the build architecture.
by_arch() {
    case "$(dpkg --print-architecture)" in
        amd64) echo "$1" ;;
        arm64) echo "$2" ;;
        *) echo "unsupported architecture" >&2; return 1 ;;
    esac
}
