#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]] || [[ "$1" != "dev" && "$1" != "prod" ]]; then
  echo "Usage: $0 <dev|prod>" >&2
  exit 1
fi

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "${ROOT_DIR}"
source "${ROOT_DIR}/scripts/ci/setup-go.sh"
test -f dist/function.zip
cdk deploy FincardCognitoPreTokenWorker -c environment="$1" --require-approval never
