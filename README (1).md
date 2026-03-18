# Hyperledger Fabric Asset Management

A blockchain-based system for managing and tracking financial dealer assets using Hyperledger Fabric. Built in **Go** as required.

---

## Project Structure

```
fabric-asset-management/
├── chaincode/
│   └── asset-transfer/
│       ├── smartcontract.go   # Chaincode (smart contract)
│       └── go.mod
├── rest-api/
│   ├── main.go                # REST API server
│   ├── go.mod
│   └── Dockerfile
├── docker-compose.yml
└── README.md
```

---

## Asset Data Model

| Field        | Type    | Description                         |
|--------------|---------|-------------------------------------|
| DEALERID     | string  | Unique dealer identifier (key)      |
| MSISDN       | string  | Mobile number                       |
| MPIN         | string  | Mobile PIN                          |
| BALANCE      | float64 | Account balance                     |
| STATUS       | string  | Account status (ACTIVE / INACTIVE)  |
| TRANSAMOUNT  | float64 | Last transaction amount             |
| TRANSTYPE    | string  | Transaction type (CREDIT / DEBIT)   |
| REMARKS      | string  | Transaction remarks                 |

---

## Level 1 – Setup Hyperledger Fabric Test Network

### Prerequisites

```bash
# Install Docker and Docker Compose
sudo apt-get install -y docker.io docker-compose

# Install Go 1.21+
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# Install Fabric samples, binaries, and Docker images
curl -sSL https://bit.ly/2ysbOFE | bash -s
cd fabric-samples/test-network
```

### Start the Test Network

```bash
# Bring up the network with a channel named mychannel
./network.sh up createChannel -c mychannel -ca
```

---

## Level 2 – Deploy and Test the Smart Contract

### Package and Deploy the Chaincode

```bash
# From fabric-samples/test-network directory

# Set peer CLI environment for Org1
export PATH=${PWD}/../bin:$PATH
export FABRIC_CFG_PATH=${PWD}/../config/

export CORE_PEER_TLS_ENABLED=true
export CORE_PEER_LOCALMSPID="Org1MSP"
export CORE_PEER_TLS_ROOTCERT_FILE=${PWD}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt
export CORE_PEER_MSPCONFIGPATH=${PWD}/organizations/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp
export CORE_PEER_ADDRESS=localhost:7051

# Package the chaincode
peer lifecycle chaincode package basic.tar.gz \
  --path ../../fabric-asset-management/chaincode/asset-transfer \
  --lang golang \
  --label basic_1.0

# Install on Org1 peer
peer lifecycle chaincode install basic.tar.gz

# Get the package ID
peer lifecycle chaincode queryinstalled

# Set PACKAGE_ID from output above, e.g.:
export PACKAGE_ID=basic_1.0:xxxxxxxx

# Approve for Org1
peer lifecycle chaincode approveformyorg \
  -o localhost:7050 \
  --ordererTLSHostnameOverride orderer.example.com \
  --channelID mychannel \
  --name basic \
  --version 1.0 \
  --package-id $PACKAGE_ID \
  --sequence 1 \
  --tls \
  --cafile "${PWD}/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem"

# Switch to Org2 and approve
export CORE_PEER_LOCALMSPID="Org2MSP"
export CORE_PEER_TLS_ROOTCERT_FILE=${PWD}/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt
export CORE_PEER_MSPCONFIGPATH=${PWD}/organizations/peerOrganizations/org2.example.com/users/Admin@org2.example.com/msp
export CORE_PEER_ADDRESS=localhost:9051

peer lifecycle chaincode install basic.tar.gz
peer lifecycle chaincode approveformyorg \
  -o localhost:7050 \
  --ordererTLSHostnameOverride orderer.example.com \
  --channelID mychannel \
  --name basic \
  --version 1.0 \
  --package-id $PACKAGE_ID \
  --sequence 1 \
  --tls \
  --cafile "${PWD}/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem"

# Commit the chaincode definition
peer lifecycle chaincode commit \
  -o localhost:7050 \
  --ordererTLSHostnameOverride orderer.example.com \
  --channelID mychannel \
  --name basic \
  --version 1.0 \
  --sequence 1 \
  --tls \
  --cafile "${PWD}/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem" \
  --peerAddresses localhost:7051 \
  --tlsRootCertFiles "${PWD}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt" \
  --peerAddresses localhost:9051 \
  --tlsRootCertFiles "${PWD}/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt"
```

### Test the Chaincode via CLI

```bash
# Switch back to Org1
export CORE_PEER_LOCALMSPID="Org1MSP"
export CORE_PEER_ADDRESS=localhost:7051
export CORE_PEER_MSPCONFIGPATH=${PWD}/organizations/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp
export CORE_PEER_TLS_ROOTCERT_FILE=${PWD}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt

ORDERER_CA="${PWD}/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem"

# Init ledger with sample data
peer chaincode invoke \
  -o localhost:7050 --ordererTLSHostnameOverride orderer.example.com \
  --tls --cafile "$ORDERER_CA" \
  -C mychannel -n basic \
  --peerAddresses localhost:7051 --tlsRootCertFiles "${CORE_PEER_TLS_ROOTCERT_FILE}" \
  -c '{"function":"InitLedger","Args":[]}'

# Create a new asset
peer chaincode invoke \
  -o localhost:7050 --ordererTLSHostnameOverride orderer.example.com \
  --tls --cafile "$ORDERER_CA" \
  -C mychannel -n basic \
  --peerAddresses localhost:7051 --tlsRootCertFiles "${CORE_PEER_TLS_ROOTCERT_FILE}" \
  -c '{"function":"CreateAsset","Args":["DEALER004","9001234567","0000","20000","ACTIVE","500","CREDIT","New dealer"]}'

# Read an asset (query – does not need orderer)
peer chaincode query -C mychannel -n basic \
  -c '{"function":"ReadAsset","Args":["DEALER001"]}'

# Get all assets
peer chaincode query -C mychannel -n basic \
  -c '{"function":"GetAllAssets","Args":[]}'

# Get asset history
peer chaincode query -C mychannel -n basic \
  -c '{"function":"GetAssetHistory","Args":["DEALER001"]}'
```

---

## Level 3 – REST API

### Run Locally

```bash
cd rest-api
go mod tidy

# Export paths pointing to your test-network crypto material
export CRYPTO_PATH=../../fabric-samples/test-network/organizations/peerOrganizations/org1.example.com
export CERT_PATH=$CRYPTO_PATH/users/User1@org1.example.com/msp/signcerts/cert.pem
export KEY_PATH=$CRYPTO_PATH/users/User1@org1.example.com/msp/keystore/
export TLS_CERT_PATH=$CRYPTO_PATH/peers/peer0.org1.example.com/tls/ca.crt

go run main.go
```

### Build and Run Docker Image

```bash
cd rest-api

# Build the image
docker build -t asset-management-api:1.0 .

# Run the container (mount crypto material from host)
docker run -d \
  --name asset-api \
  -p 8080:8080 \
  -e PEER_ENDPOINT=host.docker.internal:7051 \
  -e GATEWAY_PEER=peer0.org1.example.com \
  -v $(pwd)/../../fabric-samples/test-network/organizations/peerOrganizations:/crypto \
  -e CRYPTO_PATH=/crypto/org1.example.com \
  -e CERT_PATH=/crypto/org1.example.com/users/User1@org1.example.com/msp/signcerts/cert.pem \
  -e KEY_PATH=/crypto/org1.example.com/users/User1@org1.example.com/msp/keystore/ \
  -e TLS_CERT_PATH=/crypto/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt \
  --network fabric_test \
  asset-management-api:1.0
```

Or use Docker Compose from the project root:

```bash
FABRIC_CRYPTO_PATH=../fabric-samples/test-network/organizations/peerOrganizations \
  docker-compose up -d
```

---

## REST API Endpoints

| Method | Endpoint                    | Description                        |
|--------|-----------------------------|------------------------------------|
| POST   | /api/assets/init            | Initialise ledger with sample data |
| GET    | /api/assets                 | Get all assets                     |
| POST   | /api/assets                 | Create a new asset                 |
| GET    | /api/assets/{id}            | Get a single asset by DEALERID     |
| PUT    | /api/assets/{id}            | Update an existing asset           |
| DELETE | /api/assets/{id}            | Delete an asset                    |
| GET    | /api/assets/{id}/history    | Get full transaction history       |

### Example Requests

```bash
BASE=http://localhost:8080

# Init ledger
curl -X POST $BASE/api/assets/init

# Get all assets
curl $BASE/api/assets

# Get single asset
curl $BASE/api/assets/DEALER001

# Create asset
curl -X POST $BASE/api/assets \
  -H "Content-Type: application/json" \
  -d '{
    "DEALERID": "DEALER005",
    "MSISDN": "9000011111",
    "MPIN": "1111",
    "BALANCE": 30000,
    "STATUS": "ACTIVE",
    "TRANSAMOUNT": 1500,
    "TRANSTYPE": "CREDIT",
    "REMARKS": "New account opening"
  }'

# Update asset
curl -X PUT $BASE/api/assets/DEALER005 \
  -H "Content-Type: application/json" \
  -d '{
    "MSISDN": "9000011111",
    "MPIN": "2222",
    "BALANCE": 28500,
    "STATUS": "ACTIVE",
    "TRANSAMOUNT": 1500,
    "TRANSTYPE": "DEBIT",
    "REMARKS": "Withdrawal processed"
  }'

# Get history
curl $BASE/api/assets/DEALER005/history

# Delete asset
curl -X DELETE $BASE/api/assets/DEALER005
```

### Sample Success Response

```json
{
  "success": true,
  "data": {
    "DEALERID": "DEALER001",
    "MSISDN": "9876543210",
    "MPIN": "1234",
    "BALANCE": 50000,
    "STATUS": "ACTIVE",
    "TRANSAMOUNT": 1000,
    "TRANSTYPE": "CREDIT",
    "REMARKS": "Initial deposit"
  }
}
```

---

## Teardown

```bash
# Stop the test network
cd fabric-samples/test-network
./network.sh down

# Stop the API container
docker stop asset-api && docker rm asset-api
```
