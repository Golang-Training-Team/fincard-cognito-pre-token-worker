#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "${ROOT_DIR}"
source "${ROOT_DIR}/scripts/ci/setup-go.sh"

mkdir -p "${CACHE_DIR}/bin"
GOLANGCI_LINT_BIN="${CACHE_DIR}/bin/golangci-lint"
GOLANGCI_LINT_VERSION="${GOLANGCI_LINT_VERSION:-v2.4.0}"
if [[ ! -x "${GOLANGCI_LINT_BIN}" ]] || [[ "$("${GOLANGCI_LINT_BIN}" version 2>/dev/null || true)" != *"${GOLANGCI_LINT_VERSION}"* ]]; then
  GOBIN="${CACHE_DIR}/bin" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@"${GOLANGCI_LINT_VERSION}"
fi

"${GOLANGCI_LINT_BIN}" run -c "${ROOT_DIR}/.golangci.yaml" ./...
