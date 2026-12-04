#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VERSION="${1:-$(git -C "${ROOT_DIR}" describe --tags --always --dirty 2>/dev/null || echo dev)}"
OUT_DIR="${ROOT_DIR}/dist"

mkdir -p "${OUT_DIR}"

targets=(
    "darwin/arm64"
    "darwin/amd64"
    "linux/amd64"
    "linux/arm64"
    "windows/amd64"
    "windows/arm64"
)

for target in "${targets[@]}"; do
    goos="${target%/*}"
    goarch="${target#*/}"
    ext=""
    [[ ${goos} == windows ]] && ext=".exe"
    output="${OUT_DIR}/pc-${goos}-${goarch}${ext}"
    printf '==> Building %s (%s)\n' "${output}" "${VERSION}"
    (
        cd "${ROOT_DIR}"
        CGO_ENABLED=0 GOOS="${goos}" GOARCH="${goarch}" \
            go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" \
            -o "${output}" ./cmd/pc
    )
done

printf 'Done. Binaries written to %s\n' "${OUT_DIR}"
