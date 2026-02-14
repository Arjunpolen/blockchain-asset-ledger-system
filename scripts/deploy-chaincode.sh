#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
SAFE_ROOT="${FABRIC_SAFE_ROOT:-/tmp/sfalcon}"
NETWORK_DIR="${SAFE_ROOT}/fabric-samples/test-network"
CHAINCODE_NAME="${CHAINCODE_NAME:-asset-manager}"
CHAINCODE_PATH="${CHAINCODE_PATH:-../../chaincode/asset-manager}"
CHANNEL_NAME="${CHANNEL_NAME:-mychannel}"

ensure_safe_root_link() {
  local target="$1"
  local link_path="$2"

  if [[ -e "${link_path}" && ! -L "${link_path}" ]]; then
    local backup_path="${link_path}.bak.$(date +%s)"
    mv "${link_path}" "${backup_path}"
    echo "Moved existing non-symlink ${link_path} to ${backup_path}"
  fi

  ln -sfn "${target}" "${link_path}"
}

ensure_safe_root_link "${ROOT_DIR}" "${SAFE_ROOT}"

cd "${NETWORK_DIR}"

PWD="${NETWORK_DIR}" \
GOPROXY="${GOPROXY:-https://proxy.golang.org,direct}" \
GOSUMDB="${GOSUMDB:-sum.golang.org}" \
./network.sh deployCC \
  -ccn "${CHAINCODE_NAME}" \
  -ccp "${CHAINCODE_PATH}" \
  -ccl go \
  -c "${CHANNEL_NAME}"

echo "Chaincode ${CHAINCODE_NAME} deployed on ${CHANNEL_NAME}."
