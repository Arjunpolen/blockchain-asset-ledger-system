# Hyperledger Fabric Asset Manager

## 1. Project Summary

This project implements an asset/account management system for a financial workflow on Hyperledger Fabric test network.

Core capabilities:

- Create account assets
- Update asset balance/status and transaction metadata
- Read asset state from world state
- Retrieve full asset transaction history
- Expose chaincode operations through a REST API
- Containerize REST API with Docker

The required asset fields are implemented:

- `DEALERID`
- `MSISDN`
- `MPIN`
- `BALANCE`
- `STATUS`
- `TRANSAMOUNT`
- `TRANSTYPE`
- `REMARKS`

Additional field:

- `OWNER`

---

## 2. Repository Structure

```text
.
├── chaincode/
│   ├── assetcontract/                 # Existing Java chaincode work (kept intact)
│   └── asset-manager/                 # New Go chaincode
│       ├── go.mod
│       ├── go.sum
│       └── main.go
├── api/                               # Go REST API (Fabric Gateway client)
│   ├── .dockerignore
│   ├── Dockerfile
│   ├── go.mod
│   ├── go.sum
│   ├── main.go
│   └── web/                           # Embedded static UI (served at /)
│       ├── index.html
│       ├── styles.css
│       └── app.js
├── fabric-samples/                    # Fabric sample network and binaries
│   └── bin/go                         # Added Go wrapper for environments without host Go
├── scripts/                           # Project helper scripts
│   ├── network-up.sh
│   ├── deploy-chaincode.sh
│   ├── peer-org1-env.sh
│   └── test-chaincode.sh
└── PROJECT_DOCUMENTATION.md
```

---

## 3. Implemented Chaincode (Level-2)

File: `chaincode/asset-manager/main.go`

Implemented contract methods:

- `InitLedger(ctx)`
- `CreateAsset(ctx, dealerID, msisdn, mpin, initialBalance, status, owner)`
- `UpdateAsset(ctx, dealerID, newBalance, newStatus, transAmount, transType, remarks)`
- `ReadAsset(ctx, dealerID)`
- `AssetExists(ctx, dealerID)`
- `GetAllAssets(ctx)`
- `GetAssetHistory(ctx, dealerID)`

History API uses `GetHistoryForKey` and returns tx-id, timestamp, delete flag, and record snapshot.

---

## 4. Implemented REST API (Level-3)

File: `api/main.go`

Gateway integration:

- Uses Fabric Gateway Go SDK
- Connects to Org1 identity/certs
- Targets `mychannel` and chaincode `asset-manager`

Exposed endpoints:

- `POST /assets` -> `CreateAsset`
- `PUT /assets/{dealerID}` -> `UpdateAsset`
- `GET /assets/{dealerID}` -> `ReadAsset`
- `GET /assets/{dealerID}/history` -> `GetAssetHistory`
- `GET /assets` -> `GetAllAssets`
- `GET /health` -> API health
- `GET /` -> Web UI

Dockerized with `api/Dockerfile`.

---

## 5. Environment Notes

### Path-with-spaces issue (important)

Your workspace path contains spaces (`Mobile Documents`). Fabric test-network scripts can break when unquoted paths are used internally.

Workaround used in scripts:

- Create logical symlink at `/tmp/sfalcon`
- Execute network commands with:
  - `PWD=/tmp/sfalcon/fabric-samples/test-network`

Helper scripts already handle this.

### Host Go not installed

Fabric chaincode packaging for Go requires `go` in PATH.  
A wrapper is added at `fabric-samples/bin/go` that uses `hyperledger/fabric-ccenv:2.5`.

---

## 6. End-to-End Commands

### 6.1 Bring up network and channel (Level-1)

```bash
./scripts/network-up.sh
```

Expected:

- `orderer.example.com`, `peer0.org1.example.com`, `peer0.org2.example.com` up
- Channel `mychannel` created and joined

### 6.2 Deploy chaincode

```bash
./scripts/deploy-chaincode.sh
```

Optional environment override:

```bash
CHAINCODE_NAME=asset-manager CHANNEL_NAME=mychannel ./scripts/deploy-chaincode.sh
```

### 6.3 Test chaincode functions

```bash
./scripts/test-chaincode.sh
```

This script runs:

- `InitLedger`
- `CreateAsset`
- `ReadAsset`
- `UpdateAsset`
- `GetAssetHistory`
- `GetAllAssets`

---

## 7. REST API Run and Test

### 7.1 Build API image

```bash
docker build -t asset-api ./api
```

### 7.2 Run API container

```bash
docker run --rm \
  --name asset-api \
  --network fabric_test \
  -p 8080:8080 \
  -e FABRIC_MSP_ID=Org1MSP \
  -e FABRIC_CHANNEL=mychannel \
  -e FABRIC_CHAINCODE=asset-manager \
  -e FABRIC_PEER_ENDPOINT=peer0.org1.example.com:7051 \
  -e FABRIC_GATEWAY_PEER=peer0.org1.example.com \
  -e FABRIC_CRYPTO_BASE=/fabric/organizations/peerOrganizations/org1.example.com \
  -v /tmp/sfalcon/fabric-samples/test-network/organizations:/fabric/organizations:ro \
  asset-api
```

### 7.3 API examples

Open UI in browser:

```text
http://localhost:8080/
```

Create asset:

```bash
curl -X POST http://localhost:8080/assets \
  -H "Content-Type: application/json" \
  -d '{
    "dealerID":"D020",
    "msisdn":"9990011223",
    "mpin":"4321",
    "balance":1500,
    "status":"active",
    "owner":"Tomoko"
  }'
```

Update asset:

```bash
curl -X PUT http://localhost:8080/assets/D020 \
  -H "Content-Type: application/json" \
  -d '{
    "balance":1800,
    "status":"active",
    "transAmount":300,
    "transType":"deposit",
    "remarks":"salary credit"
  }'
```

Read asset:

```bash
curl http://localhost:8080/assets/D020
```

History:

```bash
curl http://localhost:8080/assets/D020/history
```

All assets:

```bash
curl http://localhost:8080/assets
```

---

## 8. Troubleshooting

- `pushd ... Mobile: No such file or directory`
  - Use the provided scripts (they force logical no-space path handling).

- `go: command not found` during deploy
  - Ensure `fabric-samples/bin/go` exists and is executable.

- `TLS handshake timeout` or `unexpected EOF` while downloading Go modules
  - Retry deploy command.
  - Keep `GOPROXY=https://proxy.golang.org,direct`.
  - Network quality directly affects first-time chaincode packaging.

- API cannot connect to gateway
  - Confirm Fabric network is up.
  - Confirm API container uses `--network fabric_test`.
  - Confirm organizations folder is mounted correctly.

---

## 9. GitHub Submission Checklist

- [ ] `chaincode/asset-manager` committed
- [ ] `api/` committed with Dockerfile
- [ ] `scripts/` committed
- [ ] `PROJECT_DOCUMENTATION.md` committed
- [ ] Sensitive files excluded (`.env`, private keys not newly added)
- [ ] Public repo updated and link shared

---

## 10. References

- https://hyperledger-fabric.readthedocs.io/en/latest/whatis.html
- https://hyperledger-fabric.readthedocs.io/en/latest/getting_started.html
- https://hyperledger-fabric.readthedocs.io/en/latest/test_network.html
- https://hyperledger-fabric.readthedocs.io/en/latest/smartcontract/smartcontract.html
- https://github.com/hyperledger/fabric-samples/tree/main/asset-transfer-basic/chaincode-go
- https://hyperledger-fabric.readthedocs.io/en/release-2.4/deploy_chaincode.html
- https://hyperledger-fabric.readthedocs.io/en/latest/gateway.html
