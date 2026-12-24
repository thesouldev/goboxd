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

# fetch URL SHA256 FILE downloads a file and verifies its checksum.
fetch() {
    command -v curl > /dev/null || apt_install ca-certificates curl
    curl -fsSL --retry 3 -o "$3" "$1"
    echo "$2  $3" | sha256sum -c -
}
