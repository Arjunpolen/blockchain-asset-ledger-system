#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"

# shellcheck source=scripts/peer-org1-env.sh
source "${ROOT_DIR}/scripts/peer-org1-env.sh"

CHANNEL_NAME="${CHANNEL_NAME:-mychannel}"
CHAINCODE_NAME="${CHAINCODE_NAME:-asset-manager}"

INVOKE_ARGS_COMMON=(
  -o localhost:7050
  --ordererTLSHostnameOverride orderer.example.com
  --tls
  --cafile "${ORDERER_CA}"
  -C "${CHANNEL_NAME}"
  -n "${CHAINCODE_NAME}"
  --peerAddresses localhost:7051
  --tlsRootCertFiles "${PEER0_ORG1_CA}"
  --peerAddresses localhost:9051
  --tlsRootCertFiles "${PEER0_ORG2_CA}"
)

peer chaincode invoke "${INVOKE_ARGS_COMMON[@]}" -c '{"function":"InitLedger","Args":[]}'
sleep 3

peer chaincode invoke "${INVOKE_ARGS_COMMON[@]}" -c '{"function":"CreateAsset","Args":["D011","9876543210","1234","1000","active","Tomoko"]}'
sleep 3

peer chaincode query -C "${CHANNEL_NAME}" -n "${CHAINCODE_NAME}" -c '{"function":"ReadAsset","Args":["D011"]}'

peer chaincode invoke "${INVOKE_ARGS_COMMON[@]}" -c '{"function":"UpdateAsset","Args":["D011","1200","active","200","deposit","Salary credit"]}'
sleep 3

peer chaincode query -C "${CHANNEL_NAME}" -n "${CHAINCODE_NAME}" -c '{"function":"GetAssetHistory","Args":["D011"]}'

peer chaincode query -C "${CHANNEL_NAME}" -n "${CHAINCODE_NAME}" -c '{"function":"GetAllAssets","Args":[]}'

echo "Chaincode invoke/query workflow completed."
