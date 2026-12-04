#!/bin/sh

set -eu

REPO="gucheen/project-commands"
BIN_NAME="pc"
INSTALL_DIR="${PC_INSTALL_DIR:-${HOME}/.local/bin}"
VERSION="${PC_VERSION:-}"

need_cmd() {
    if ! command -v "$1" >/dev/null 2>&1; then
        printf 'error: required command not found: %s\n' "$1" >&2
        exit 1
    fi
}

detect_os() {
    case "$(uname -s)" in
        Darwin) printf 'darwin' ;;
        Linux) printf 'linux' ;;
        *)
            printf 'error: unsupported OS: %s\n' "$(uname -s)" >&2
            exit 1
            ;;
    esac
}

detect_arch() {
    case "$(uname -m)" in
        x86_64 | amd64) printf 'amd64' ;;
        arm64 | aarch64) printf 'arm64' ;;
        *)
            printf 'error: unsupported architecture: %s\n' "$(uname -m)" >&2
            exit 1
            ;;
    esac
}

resolve_latest_version() {
    latest_url="$(curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/${REPO}/releases/latest")"
    tag="${latest_url##*/}"
    if [ -z "${tag}" ] || [ "${tag}" = "latest" ]; then
        printf 'error: failed to resolve latest release version for %s\n' "${REPO}" >&2
        exit 1
    fi
    printf '%s' "${tag}"
}

verify_checksum() {
    archive_file="$1"
    checksums_file="$2"
    archive_name="$(basename "${archive_file}")"

    expected="$(awk -v name="${archive_name}" '$2 == name { print $1 }' "${checksums_file}")"
    if [ -z "${expected}" ]; then
        printf 'error: checksum entry not found for %s\n' "${archive_name}" >&2
        exit 1
    fi

    if command -v sha256sum >/dev/null 2>&1; then
        actual="$(sha256sum "${archive_file}" | awk '{ print $1 }')"
    elif command -v shasum >/dev/null 2>&1; then
        actual="$(shasum -a 256 "${archive_file}" | awk '{ print $1 }')"
    else
        printf 'warning: neither sha256sum nor shasum found; skipping checksum verification\n' >&2
        return 0
    fi

    if [ "${actual}" != "${expected}" ]; then
        printf 'error: checksum mismatch for %s\n  expected: %s\n  actual:   %s\n' "${archive_name}" "${expected}" "${actual}" >&2
        exit 1
    fi
}

main() {
    need_cmd curl
    need_cmd tar

    os="$(detect_os)"
    arch="$(detect_arch)"

    if [ -z "${VERSION}" ]; then
        VERSION="$(resolve_latest_version)"
    fi
    case "${VERSION}" in
        v*) ;;
        *) VERSION="v${VERSION}" ;;
    esac
    ver_no_v="${VERSION#v}"

    archive_name="${BIN_NAME}_${ver_no_v}_${os}_${arch}.tar.gz"
    base_url="https://github.com/${REPO}/releases/download/${VERSION}"

    tmp_dir="$(mktemp -d)"
    trap 'rm -rf "${tmp_dir}"' EXIT INT TERM

    printf '==> Downloading %s (%s/%s)...\n' "${VERSION}" "${os}" "${arch}"
    curl -fsSL "${base_url}/${archive_name}" -o "${tmp_dir}/${archive_name}"
    curl -fsSL "${base_url}/checksums.txt" -o "${tmp_dir}/checksums.txt"

    printf '==> Verifying checksum...\n'
    verify_checksum "${tmp_dir}/${archive_name}" "${tmp_dir}/checksums.txt"

    tar -xzf "${tmp_dir}/${archive_name}" -C "${tmp_dir}"

    mkdir -p "${INSTALL_DIR}"
    install_path="${INSTALL_DIR}/${BIN_NAME}"
    cp "${tmp_dir}/${BIN_NAME}" "${install_path}"
    chmod 0755 "${install_path}"

    printf '==> Installed %s to %s\n' "${BIN_NAME}" "${install_path}"

    case ":${PATH}:" in
        *":${INSTALL_DIR}:"*) ;;
        *)
            printf '\nNote: %s is not in your PATH. Add it to your shell config, e.g.:\n' "${INSTALL_DIR}"
            printf '  export PATH="%s:$PATH"\n' "${INSTALL_DIR}"
            ;;
    esac
}

main "$@"
