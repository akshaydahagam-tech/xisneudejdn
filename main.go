package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-gateway/pkg/identity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

// ----- Configuration loaded from environment variables -----

var (
	mspID        = getEnv("MSP_ID", "Org1MSP")
	cryptoPath   = getEnv("CRYPTO_PATH", "../../fabric-samples/test-network/organizations/peerOrganizations/org1.example.com")
	certPath     = getEnv("CERT_PATH", cryptoPath+"/users/User1@org1.example.com/msp/signcerts/cert.pem")
	keyPath      = getEnv("KEY_PATH", cryptoPath+"/users/User1@org1.example.com/msp/keystore/")
	tlsCertPath  = getEnv("TLS_CERT_PATH", cryptoPath+"/peers/peer0.org1.example.com/tls/ca.crt")
	peerEndpoint = getEnv("PEER_ENDPOINT", "localhost:7051")
	gatewayPeer  = getEnv("GATEWAY_PEER", "peer0.org1.example.com")
	channelName  = getEnv("CHANNEL_NAME", "mychannel")
	chaincodeName = getEnv("CHAINCODE_NAME", "basic")
)

// Asset mirrors the chaincode Asset struct
type Asset struct {
	DealerID    string  `json:"DEALERID"`
	MSISDN      string  `json:"MSISDN"`
	MPIN        string  `json:"MPIN"`
	Balance     float64 `json:"BALANCE"`
	Status      string  `json:"STATUS"`
	TransAmount float64 `json:"TRANSTYPE"`
	TransType   string  `json:"TRANSAMOUNT"`
	Remarks     string  `json:"REMARKS"`
}

// APIResponse is the standard envelope returned by all endpoints
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// ----- Global gateway contract handle -----
var contract *client.Contract

func main() {
	// Establish gRPC connection to the Fabric peer
	grpcConn, err := newGrpcConnection()
	if err != nil {
		log.Fatalf("Failed to create gRPC connection: %v", err)
	}
	defer grpcConn.Close()

	// Build the Fabric Gateway identity & sign objects
	id, err := newIdentity()
	if err != nil {
		log.Fatalf("Failed to create identity: %v", err)
	}

	sign, err := newSign()
	if err != nil {
		log.Fatalf("Failed to create sign function: %v", err)
	}

	// Connect to the Gateway
	gw, err := client.Connect(
		id,
		client.WithSign(sign),
		client.WithClientConnection(grpcConn),
	)
	if err != nil {
		log.Fatalf("Failed to connect to gateway: %v", err)
	}
	defer gw.Close()

	// Obtain a handle to the deployed chaincode
	network := gw.GetNetwork(channelName)
	contract = network.GetContract(chaincodeName)

	// Register HTTP routes
	router := mux.NewRouter()
	router.Use(jsonContentTypeMiddleware)

	router.HandleFunc("/api/assets/init", initLedgerHandler).Methods(http.MethodPost)
	router.HandleFunc("/api/assets", getAllAssetsHandler).Methods(http.MethodGet)
	router.HandleFunc("/api/assets", createAssetHandler).Methods(http.MethodPost)
	router.HandleFunc("/api/assets/{id}", getAssetHandler).Methods(http.MethodGet)
	router.HandleFunc("/api/assets/{id}", updateAssetHandler).Methods(http.MethodPut)
	router.HandleFunc("/api/assets/{id}", deleteAssetHandler).Methods(http.MethodDelete)
	router.HandleFunc("/api/assets/{id}/history", getAssetHistoryHandler).Methods(http.MethodGet)

	port := getEnv("PORT", "8080")
	log.Printf("Asset Management REST API listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}

// ----------------------------------------------------------------
// Middleware
// ----------------------------------------------------------------

func jsonContentTypeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}

// ----------------------------------------------------------------
// Handlers
// ----------------------------------------------------------------

// POST /api/assets/init  – populate ledger with sample data
func initLedgerHandler(w http.ResponseWriter, r *http.Request) {
	_, err := contract.SubmitTransaction("InitLedger")
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("InitLedger failed: %v", err))
		return
	}
	writeSuccess(w, http.StatusOK, "Ledger initialised with sample assets")
}

// GET /api/assets  – return all assets
func getAllAssetsHandler(w http.ResponseWriter, r *http.Request) {
	result, err := contract.EvaluateTransaction("GetAllAssets")
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("GetAllAssets failed: %v", err))
		return
	}

	var assets []Asset
	if err := json.Unmarshal(result, &assets); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to parse assets")
		return
	}
	writeSuccess(w, http.StatusOK, assets)
}

// GET /api/assets/{id}  – read a single asset
func getAssetHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	dealerID := vars["id"]

	result, err := contract.EvaluateTransaction("ReadAsset", dealerID)
	if err != nil {
		writeError(w, http.StatusNotFound, fmt.Sprintf("ReadAsset failed: %v", err))
		return
	}

	var asset Asset
	if err := json.Unmarshal(result, &asset); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to parse asset")
		return
	}
	writeSuccess(w, http.StatusOK, asset)
}

// POST /api/assets  – create a new asset
func createAssetHandler(w http.ResponseWriter, r *http.Request) {
	var req Asset
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	_, err := contract.SubmitTransaction(
		"CreateAsset",
		req.DealerID,
		req.MSISDN,
		req.MPIN,
		strconv.FormatFloat(req.Balance, 'f', 2, 64),
		req.Status,
		strconv.FormatFloat(req.TransAmount, 'f', 2, 64),
		req.TransType,
		req.Remarks,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("CreateAsset failed: %v", err))
		return
	}
	writeSuccess(w, http.StatusCreated, "Asset created successfully")
}

// PUT /api/assets/{id}  – update an existing asset
func updateAssetHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	dealerID := vars["id"]

	var req Asset
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	req.DealerID = dealerID

	_, err := contract.SubmitTransaction(
		"UpdateAsset",
		req.DealerID,
		req.MSISDN,
		req.MPIN,
		strconv.FormatFloat(req.Balance, 'f', 2, 64),
		req.Status,
		strconv.FormatFloat(req.TransAmount, 'f', 2, 64),
		req.TransType,
		req.Remarks,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("UpdateAsset failed: %v", err))
		return
	}
	writeSuccess(w, http.StatusOK, "Asset updated successfully")
}

// DELETE /api/assets/{id}  – delete an asset
func deleteAssetHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	dealerID := vars["id"]

	_, err := contract.SubmitTransaction("DeleteAsset", dealerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("DeleteAsset failed: %v", err))
		return
	}
	writeSuccess(w, http.StatusOK, "Asset deleted successfully")
}

// GET /api/assets/{id}/history  – retrieve transaction history
func getAssetHistoryHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	dealerID := vars["id"]

	result, err := contract.EvaluateTransaction("GetAssetHistory", dealerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("GetAssetHistory failed: %v", err))
		return
	}

	var history []map[string]interface{}
	if err := json.Unmarshal(result, &history); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to parse history")
		return
	}
	writeSuccess(w, http.StatusOK, history)
}

// ----------------------------------------------------------------
// Fabric Gateway helpers
// ----------------------------------------------------------------

func newGrpcConnection() (*grpc.ClientConn, error) {
	tlsCert, err := loadCertificate(tlsCertPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load TLS cert: %w", err)
	}

	creds := credentials.NewClientTLSFromCert(tlsCert, gatewayPeer)
	return grpc.Dial(peerEndpoint, grpc.WithTransportCredentials(creds))
}

func newIdentity() (*identity.X509Identity, error) {
	cert, err := loadCertificate(certPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load signing cert: %w", err)
	}
	return identity.NewX509Identity(mspID, cert)
}

func newSign() (identity.Sign, error) {
	// Locate private key file inside the keystore directory
	files, err := os.ReadDir(keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read keystore directory %s: %w", keyPath, err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no private key found in %s", keyPath)
	}

	privateKeyPEM, err := os.ReadFile(filepath.Join(keyPath, files[0].Name()))
	if err != nil {
		return nil, fmt.Errorf("failed to read private key: %w", err)
	}

	privateKey, err := identity.PrivateKeyFromPEM(privateKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	return identity.NewPrivateKeySign(privateKey)
}

func loadCertificate(path string) (interface{}, error) {
	certPEM, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read cert file %s: %w", path, err)
	}
	return identity.CertificateFromPEM(certPEM)
}

// ----------------------------------------------------------------
// Response helpers
// ----------------------------------------------------------------

func writeSuccess(w http.ResponseWriter, statusCode int, data interface{}) {
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(APIResponse{Success: true, Data: data})
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(APIResponse{Success: false, Error: message})
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
