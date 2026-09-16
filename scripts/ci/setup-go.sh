#!/usr/bin/env bash
set -euo pipefail

GO_VERSION="${GO_VERSION:-1.25.12}"
DETECTED_OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
DETECTED_ARCH="$(uname -m)"
case "${DETECTED_ARCH}" in
  x86_64) DETECTED_ARCH="amd64" ;;
  arm64|aarch64) DETECTED_ARCH="arm64" ;;
esac

GO_OS="${GO_OS:-${DETECTED_OS}}"
GO_ARCH="${GO_ARCH:-${DETECTED_ARCH}}"
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
CACHE_DIR="${HOME}/.toolcache"
GO_ROOT="${CACHE_DIR}/go"
ARCHIVE_NAME="go${GO_VERSION}.${GO_OS}-${GO_ARCH}.tar.gz"
DOWNLOAD_URL="https://go.dev/dl/${ARCHIVE_NAME}"

mkdir -p "${CACHE_DIR}"
if [[ ! -x "${GO_ROOT}/bin/go" ]] || [[ "$("${GO_ROOT}/bin/go" version 2>/dev/null || true)" != *"go${GO_VERSION}"* ]]; then
  rm -rf "${GO_ROOT}"
  curl -fsSL "${DOWNLOAD_URL}" -o "${CACHE_DIR}/${ARCHIVE_NAME}"
  tar -C "${CACHE_DIR}" -xzf "${CACHE_DIR}/${ARCHIVE_NAME}"
fi

export GOROOT="${GO_ROOT}"
export PATH="${GOROOT}/bin:${PATH}"
export GOCACHE="${CACHE_DIR}/gocache"
export GOMODCACHE="${CACHE_DIR}/gomodcache"
export GOFLAGS="${GOFLAGS:-} -modcacherw"

mkdir -p "${GOCACHE}" "${GOMODCACHE}"
chmod -R u+w "${GOCACHE}" "${GOMODCACHE}" 2>/dev/null || true
go version
