#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
SAFE_ROOT="${FABRIC_SAFE_ROOT:-/tmp/sfalcon}"
NETWORK_DIR="${SAFE_ROOT}/fabric-samples/test-network"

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

export PATH="${SAFE_ROOT}/fabric-samples/bin:${PATH}"
export FABRIC_CFG_PATH="${SAFE_ROOT}/fabric-samples/config"
export CORE_PEER_TLS_ENABLED=true
export CORE_PEER_LOCALMSPID="Org1MSP"
export CORE_PEER_TLS_ROOTCERT_FILE="${NETWORK_DIR}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt"
export CORE_PEER_MSPCONFIGPATH="${NETWORK_DIR}/organizations/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp"
export CORE_PEER_ADDRESS=localhost:7051
export ORDERER_CA="${NETWORK_DIR}/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem"
export PEER0_ORG1_CA="${NETWORK_DIR}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt"
export PEER0_ORG2_CA="${NETWORK_DIR}/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt"

echo "Org1 peer environment exported."
