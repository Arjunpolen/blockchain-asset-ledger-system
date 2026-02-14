# Hyperledger Fabric Asset Manager
## Super Simple + Super Detailed Project Guide

This guide explains the entire project in very simple words and very small steps.
If you follow this document from top to bottom, you can run, test, demo, and explain the project clearly.

---

## 1. Start Here (Very Important)

### What this project is
This project is a **digital account system** built on **Hyperledger Fabric blockchain**.

Think like this:
- A normal app saves data in a normal database.
- This app saves data in a blockchain network so changes are trackable and harder to tamper.

### What you can do
You can:
1. Create an account-like asset.
2. Update balance and status.
3. Read the latest asset data.
4. View full history of changes.
5. Use a web UI or API calls.

### Why this was built
This was built for an internship assignment with 3 levels:
1. Bring up Fabric network.
2. Build chaincode (business logic).
3. Build REST API + Docker + usable frontend.

---

## 2. Explain Like You Are 5 (ELI5)

Imagine a school notebook:
- Every time someone changes a mark, teacher writes a new line.
- Old lines are never erased.
- Anyone can check who changed what and when.

In this project:
- The "notebook" is blockchain.
- Each account is an "asset".
- Update means adding a new blockchain record.
- History shows all old + new versions.

So this project is like a **magic notebook that remembers every change forever**.

---

## 3. Big Picture Architecture

```text
Browser / Postman / curl
        |
        v
Go REST API (api/main.go)
        |
        v
Fabric Gateway SDK
        |
        v
Peer endorses transaction
        |
        v
Orderer orders transactions into blocks
        |
        v
Peers commit blocks
        |
        v
World State (latest data) + Blockchain (full history)
```

### Simple meaning of each part
- **Browser/UI**: Where user clicks buttons.
- **REST API**: Middle layer that accepts HTTP and talks to blockchain.
- **Chaincode**: Rules for create/update/read/history.
- **World State**: Latest value only.
- **Blockchain**: Full timeline of all changes.

---

## 4. Project Folder Map (What Lives Where)

```text
.
├── chaincode/
│   ├── assetcontract/                 # Older Java work (kept)
│   └── asset-manager/                 # Main Go chaincode used now
│       ├── main.go
│       ├── go.mod
│       └── go.sum
├── api/
│   ├── main.go                        # Go REST API server
│   ├── Dockerfile                     # API container build
│   ├── web/                           # Embedded frontend
│   │   ├── index.html
│   │   ├── styles.css
│   │   └── app.js
│   ├── go.mod
│   └── go.sum
├── scripts/
│   ├── network-up.sh                  # Start Fabric test network + channel
│   ├── deploy-chaincode.sh            # Deploy chaincode
│   ├── peer-org1-env.sh               # Export Org1 CLI env
│   └── test-chaincode.sh              # Invoke/query test flow
├── fabric-samples/                    # Hyperledger sample network files
├── README.md
└── PROJECT_DOCUMENTATION.md
```

---

## 5. Data Model (What One Asset Looks Like)

Each asset has:
- `dealerID` (unique id)
- `msisdn` (phone-like number)
- `mpin` (pin)
- `balance` (money value)
- `status` (active/inactive)
- `transAmount` (latest transaction amount)
- `transType` (deposit/withdrawal/etc.)
- `remarks` (message)
- `owner` (person name)

Example:

```json
{
  "dealerID": "D100",
  "msisdn": "9990011223",
  "mpin": "4321",
  "balance": 1500,
  "status": "active",
  "transAmount": 0,
  "transType": "create",
  "remarks": "asset created",
  "owner": "Tomoko"
}
```

---

## 6. Prerequisites (Before Running)

Install and keep ready:
1. Docker Desktop (must be running).
2. Git.
3. Terminal (zsh/bash).

Check quickly:

```bash
docker --version
docker ps
git --version
```

If `docker ps` fails, start Docker Desktop first.

---

## 7. Path Issue You Must Understand

Your workspace path includes spaces (`Mobile Documents`).
Some Fabric scripts fail with paths containing spaces.

### Fix used in this project
We use a safe path link:
- `/tmp/sfalcon`

Scripts now auto-handle this correctly.
If `/tmp/sfalcon` is a normal folder, scripts move it to a backup and recreate proper symlink.

---

## 8. End-to-End Run Guide (From Zero)

Run these commands from project root:

```bash
cd "/Users/arjunpolenwar/Library/Mobile Documents/com~apple~CloudDocs/sfalcon"
```

### Step 1: Start network + channel

```bash
./scripts/network-up.sh
```

What this does:
1. Creates/fixes `/tmp/sfalcon` link.
2. Goes to Fabric test-network.
3. Runs network down (cleanup).
4. Starts network and channel `mychannel` with CA.

Expected containers include:
- `orderer.example.com`
- `peer0.org1.example.com`
- `peer0.org2.example.com`

### Step 2: Deploy chaincode

```bash
./scripts/deploy-chaincode.sh
```

What this does:
1. Uses the same safe path.
2. Deploys Go chaincode `asset-manager` on `mychannel`.

### Step 3: Build API image

```bash
docker build -t asset-api ./api
```

### Step 4: Run API container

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

### Step 5: Open UI

```text
http://localhost:8080/
```

On macOS:

```bash
open http://localhost:8080/
```

### Step 6: Health check (optional)

```bash
curl http://localhost:8080/health
```

Expected:

```json
{"success":true,"message":"ok","data":{"chaincode":"asset-manager","channel":"mychannel"}}
```

---

## 9. Frontend UI Guide (What to Click)

The UI has these sections:
1. **Create Asset**
2. **Update Asset**
3. **Read Asset**
4. **Asset History**
5. **All Assets Table**
6. **Contact Section**

### 9.1 Create Asset
Fill fields and click `Create Asset`.
- Required: dealerID, msisdn, mpin, balance, status
- Optional: owner

### 9.2 Update Asset
Fill:
- dealerID
- new balance
- status
- trans amount
- trans type
- remarks
Then click `Update Asset`.

### 9.3 Read Asset
Enter dealerID and click `Fetch Asset`.
You will see a key-value table.

### 9.4 Asset History
Enter dealerID and click `Fetch History`.
You will see a history table with tx id, timestamp, type, amount, balance, status, remarks.

### 9.5 All Assets
Click `Load Asset List`.
You will see all current assets in a professional table.

### UI design notes
- Cream theme
- 3D blockchain logo in header and hero
- Responsive layout for desktop/mobile
- Status badges (`active`, `inactive`, `deleted`)

---

## 10. API Reference (Full)

Base URL:

```text
http://localhost:8080
```

### 10.1 `GET /health`
Purpose: Check if API is alive and connected config is loaded.

### 10.2 `POST /assets`
Purpose: Create asset.

Request body:

```json
{
  "dealerID": "D020",
  "msisdn": "9990011223",
  "mpin": "4321",
  "balance": 1500,
  "status": "active",
  "owner": "Tomoko"
}
```

### 10.3 `PUT /assets/{dealerID}`
Purpose: Update asset.

Request body:

```json
{
  "balance": 1800,
  "status": "active",
  "transAmount": 300,
  "transType": "deposit",
  "remarks": "salary credit"
}
```

### 10.4 `GET /assets/{dealerID}`
Purpose: Read latest state for one asset.

### 10.5 `GET /assets/{dealerID}/history`
Purpose: Read full history for one asset.

### 10.6 `GET /assets`
Purpose: Read all assets from world state.

---

## 11. Chaincode Functions Explained Simply

File: `chaincode/asset-manager/main.go`

### 11.1 `InitLedger`
Seeds starter data (`D001`, `D002`, `D003`).

### 11.2 `CreateAsset`
- checks if id already exists
- checks balance is not negative
- writes new asset to ledger

### 11.3 `UpdateAsset`
- reads current asset
- checks balance not negative
- updates fields
- saves updated version

### 11.4 `ReadAsset`
Returns one asset by dealerID.

### 11.5 `AssetExists`
Returns true/false if asset exists.

### 11.6 `GetAllAssets`
Iterates world state and returns all.

### 11.7 `GetAssetHistory`
Uses Fabric history API and returns:
- tx id
- timestamp
- delete flag
- record snapshot

---

## 12. API Server Internals (Simple + Technical)

File: `api/main.go`

### Startup flow
1. Read env config.
2. Read cert + key files.
3. Open gRPC TLS connection to peer.
4. Connect Fabric Gateway.
5. Get `mychannel` + contract `asset-manager`.
6. Register HTTP routes.
7. Serve embedded web UI at `/`.

### Important routes handled
- `/health`
- `/assets`
- `/assets/{dealerID}`
- `/assets/{dealerID}/history`
- `/` static frontend

### Error strategy
- Invalid JSON -> HTTP 400
- Chaincode/gateway errors -> HTTP 400 with readable message
- Wrong method -> HTTP 405
- Unknown route -> HTTP 404

---

## 13. Script-by-Script Breakdown

### 13.1 `scripts/network-up.sh`
Purpose: start clean network and create channel.

### 13.2 `scripts/deploy-chaincode.sh`
Purpose: deploy Go chaincode onto channel.

### 13.3 `scripts/peer-org1-env.sh`
Purpose: export Org1 peer CLI environment variables.

### 13.4 `scripts/test-chaincode.sh`
Purpose: run invoke/query flow:
- InitLedger
- CreateAsset
- ReadAsset
- UpdateAsset
- GetAssetHistory
- GetAllAssets

---

## 14. Full Test Flow You Can Demo in Interview

### Terminal A (keep API running)
Run the `docker run ... asset-api` command.

### Terminal B (test quickly)

```bash
curl http://localhost:8080/health
curl http://localhost:8080/assets
curl http://localhost:8080/assets/D001
curl http://localhost:8080/assets/D001/history
```

### UI demo flow
1. Open `http://localhost:8080/`.
2. Create new asset `D900`.
3. Update `D900` balance.
4. Read `D900`.
5. Open history for `D900`.
6. Load all assets table.

This clearly demonstrates all assignment levels.

---

## 15. Common Problems and Exact Fixes

### Problem A: `404` on `/`
Cause: old API image.

Fix:

```bash
docker stop asset-api 2>/dev/null || true
docker build --no-cache -t asset-api ./api
# run container again
```

### Problem B: TLS cert not found in container
Error example:
`failed to read TLS certificate ... no such file or directory`

Cause: wrong mount path or broken `/tmp/sfalcon`.

Fix:
1. Run `./scripts/network-up.sh` again (it repairs safe path handling).
2. Re-run container command.

### Problem C: Docker daemon not running
Fix: start Docker Desktop.

### Problem D: Browser not showing latest UI
Fix:
- Hard refresh (`Cmd + Shift + R`).
- Or open `http://localhost:8080/?v=2`.

### Problem E: `go` command not found during deploy
This project includes wrapper at `fabric-samples/bin/go`.
Use provided scripts instead of manual random commands.

---

## 16. Security and Real-World Notes

Current project is assignment/demo friendly, not production hardened.

### What is okay for assignment
- basic validation
- readable API errors
- single-organization API identity

### What you would add for production
1. Auth (JWT/OAuth/mTLS)
2. Input sanitization + stronger validations
3. Role-based access control
4. Better secrets handling
5. Monitoring + metrics + alerting
6. CI/CD + automated tests

---

## 17. Glossary (Tiny Dictionary)

- **Blockchain**: shared ledger where old records stay.
- **Ledger**: storage of all blockchain transactions.
- **World State**: latest values only.
- **Chaincode**: smart contract/business logic in Fabric.
- **Peer**: node that runs chaincode and stores ledger.
- **Orderer**: node that orders transactions into blocks.
- **Channel**: private communication lane in Fabric.
- **Gateway**: client SDK layer used by applications.

---

## 18. Quick Daily Commands Cheat Sheet

```bash
# start network
./scripts/network-up.sh

# deploy chaincode
./scripts/deploy-chaincode.sh

# build api
docker build -t asset-api ./api

# run api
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

# open ui
open http://localhost:8080/
```

---

## 19. Final Verification Checklist

Before saying "project done", verify all are true:
1. Fabric containers are running.
2. Chaincode deployed successfully.
3. `/health` returns success.
4. UI opens at `/`.
5. Create works.
6. Update works.
7. Read works.
8. History works.
9. All-assets table loads.

If all 9 pass, your project is running correctly.

---

## 20. Git Push Preparation (Next Step)

To push to Git, you need:
1. A local git repository (`.git` folder)
2. A remote URL (GitHub/GitLab)
3. Commit created
4. Push command

At the time of writing this doc update, this folder has no initialized git repository yet.
So first you must initialize or open the correct git repo directory.

