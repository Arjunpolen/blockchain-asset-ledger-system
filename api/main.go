package main

import (
	"crypto/x509"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-gateway/pkg/hash"
	"github.com/hyperledger/fabric-gateway/pkg/identity"
	"github.com/hyperledger/fabric-protos-go-apiv2/gateway"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"
)

//go:embed web/*
var webFiles embed.FS

type Config struct {
	Port         string
	MSPID        string
	CertPath     string
	KeyPath      string
	TLSCertPath  string
	PeerEndpoint string
	GatewayPeer  string
	ChannelName  string
	Chaincode    string
}

type Server struct {
	config     Config
	connection *grpc.ClientConn
	gateway    *client.Gateway
	contract   *client.Contract
}

type CreateAssetRequest struct {
	DealerID string  `json:"dealerID"`
	MSISDN   string  `json:"msisdn"`
	MPIN     string  `json:"mpin"`
	Balance  float64 `json:"balance"`
	Status   string  `json:"status"`
	Owner    string  `json:"owner"`
}

type UpdateAssetRequest struct {
	Balance     float64 `json:"balance"`
	Status      string  `json:"status"`
	TransAmount float64 `json:"transAmount"`
	TransType   string  `json:"transType"`
	Remarks     string  `json:"remarks"`
}

type apiResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

func main() {
	cfg := loadConfig()

	server, err := NewServer(cfg)
	if err != nil {
		log.Fatalf("failed to initialize gateway server: %v", err)
	}
	defer server.Close()

	mux, err := newMux(server)
	if err != nil {
		log.Fatalf("failed to initialize routes: %v", err)
	}

	httpServer := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      requestLogger(mux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("asset-api listening on %s", httpServer.Addr)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("http server failed: %v", err)
	}
}

func newMux(server *Server) (*http.ServeMux, error) {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", server.handleHealth)
	mux.HandleFunc("/assets", server.handleAssets)
	mux.HandleFunc("/assets/", server.handleAssetByID)

	webRoot, err := fs.Sub(webFiles, "web")
	if err != nil {
		return nil, fmt.Errorf("failed to load embedded web files: %w", err)
	}

	mux.Handle("/", http.FileServer(http.FS(webRoot)))
	return mux, nil
}

func NewServer(cfg Config) (*Server, error) {
	connection, err := newGRPCConnection(cfg)
	if err != nil {
		return nil, err
	}

	id, err := newIdentity(cfg)
	if err != nil {
		connection.Close()
		return nil, err
	}

	sign, err := newSign(cfg)
	if err != nil {
		connection.Close()
		return nil, err
	}

	gw, err := client.Connect(
		id,
		client.WithSign(sign),
		client.WithHash(hash.SHA256),
		client.WithClientConnection(connection),
		client.WithEvaluateTimeout(5*time.Second),
		client.WithEndorseTimeout(15*time.Second),
		client.WithSubmitTimeout(5*time.Second),
		client.WithCommitStatusTimeout(1*time.Minute),
	)
	if err != nil {
		connection.Close()
		return nil, fmt.Errorf("failed to connect gateway: %w", err)
	}

	network := gw.GetNetwork(cfg.ChannelName)
	contract := network.GetContract(cfg.Chaincode)

	return &Server{
		config:     cfg,
		connection: connection,
		gateway:    gw,
		contract:   contract,
	}, nil
}

func (s *Server) Close() {
	if s.gateway != nil {
		s.gateway.Close()
	}
	if s.connection != nil {
		s.connection.Close()
	}
}

func loadConfig() Config {
	cryptoBase := env("FABRIC_CRYPTO_BASE", "/fabric/organizations/peerOrganizations/org1.example.com")

	return Config{
		Port:         env("PORT", "8080"),
		MSPID:        env("FABRIC_MSP_ID", "Org1MSP"),
		CertPath:     env("FABRIC_CERT_PATH", path.Join(cryptoBase, "users/User1@org1.example.com/msp/signcerts")),
		KeyPath:      env("FABRIC_KEY_PATH", path.Join(cryptoBase, "users/User1@org1.example.com/msp/keystore")),
		TLSCertPath:  env("FABRIC_TLS_CERT_PATH", path.Join(cryptoBase, "peers/peer0.org1.example.com/tls/ca.crt")),
		PeerEndpoint: env("FABRIC_PEER_ENDPOINT", "peer0.org1.example.com:7051"),
		GatewayPeer:  env("FABRIC_GATEWAY_PEER", "peer0.org1.example.com"),
		ChannelName:  env("FABRIC_CHANNEL", "mychannel"),
		Chaincode:    env("FABRIC_CHAINCODE", "asset-manager"),
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, apiResponse{
		Success: true,
		Message: "ok",
		Data: map[string]string{
			"channel":   s.config.ChannelName,
			"chaincode": s.config.Chaincode,
		},
	})
}

func (s *Server) handleAssets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.createAsset(w, r)
	case http.MethodGet:
		s.getAllAssets(w)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Success: false, Message: "method not allowed"})
	}
}

func (s *Server) handleAssetByID(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.Trim(strings.TrimPrefix(r.URL.Path, "/assets/"), "/")
	if trimmed == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{Success: false, Message: "dealerID is required"})
		return
	}

	parts := strings.Split(trimmed, "/")
	if len(parts) == 1 {
		dealerID := parts[0]
		switch r.Method {
		case http.MethodGet:
			s.readAsset(w, dealerID)
		case http.MethodPut:
			s.updateAsset(w, r, dealerID)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Success: false, Message: "method not allowed"})
		}
		return
	}

	if len(parts) == 2 && parts[1] == "history" {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Success: false, Message: "method not allowed"})
			return
		}
		s.assetHistory(w, parts[0])
		return
	}

	writeJSON(w, http.StatusNotFound, apiResponse{Success: false, Message: "route not found"})
}

func (s *Server) createAsset(w http.ResponseWriter, r *http.Request) {
	var req CreateAssetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Success: false, Message: "invalid JSON body"})
		return
	}

	if req.DealerID == "" || req.MSISDN == "" || req.MPIN == "" || req.Status == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Success: false,
			Message: "dealerID, msisdn, mpin and status are required",
		})
		return
	}

	if req.Balance < 0 {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Success: false,
			Message: "balance cannot be negative",
		})
		return
	}

	_, err := s.contract.SubmitTransaction(
		"CreateAsset",
		req.DealerID,
		req.MSISDN,
		req.MPIN,
		floatArg(req.Balance),
		req.Status,
		req.Owner,
	)
	if err != nil {
		writeContractError(w, err)
		return
	}

	asset, err := s.contract.EvaluateTransaction("ReadAsset", req.DealerID)
	if err != nil {
		writeContractError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, apiResponse{
		Success: true,
		Message: "asset created",
		Data:    decodeJSON(asset),
	})
}

func (s *Server) updateAsset(w http.ResponseWriter, r *http.Request, dealerID string) {
	var req UpdateAssetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Success: false, Message: "invalid JSON body"})
		return
	}

	if req.Status == "" || req.TransType == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Success: false,
			Message: "status and transType are required",
		})
		return
	}

	if req.Balance < 0 {
		writeJSON(w, http.StatusBadRequest, apiResponse{Success: false, Message: "balance cannot be negative"})
		return
	}

	_, err := s.contract.SubmitTransaction(
		"UpdateAsset",
		dealerID,
		floatArg(req.Balance),
		req.Status,
		floatArg(req.TransAmount),
		req.TransType,
		req.Remarks,
	)
	if err != nil {
		writeContractError(w, err)
		return
	}

	asset, err := s.contract.EvaluateTransaction("ReadAsset", dealerID)
	if err != nil {
		writeContractError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		Success: true,
		Message: "asset updated",
		Data:    decodeJSON(asset),
	})
}

func (s *Server) readAsset(w http.ResponseWriter, dealerID string) {
	result, err := s.contract.EvaluateTransaction("ReadAsset", dealerID)
	if err != nil {
		writeContractError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		Success: true,
		Data:    decodeJSON(result),
	})
}

func (s *Server) assetHistory(w http.ResponseWriter, dealerID string) {
	result, err := s.contract.EvaluateTransaction("GetAssetHistory", dealerID)
	if err != nil {
		writeContractError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		Success: true,
		Data:    decodeJSON(result),
	})
}

func (s *Server) getAllAssets(w http.ResponseWriter) {
	result, err := s.contract.EvaluateTransaction("GetAllAssets")
	if err != nil {
		writeContractError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		Success: true,
		Data:    decodeJSON(result),
	})
}

func newGRPCConnection(cfg Config) (*grpc.ClientConn, error) {
	certificatePEM, err := os.ReadFile(cfg.TLSCertPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read TLS certificate: %w", err)
	}

	certificate, err := identity.CertificateFromPEM(certificatePEM)
	if err != nil {
		return nil, fmt.Errorf("failed to parse TLS certificate: %w", err)
	}

	certPool := x509.NewCertPool()
	certPool.AddCert(certificate)

	transportCredentials := credentials.NewClientTLSFromCert(certPool, cfg.GatewayPeer)
	connection, err := grpc.NewClient(cfg.PeerEndpoint, grpc.WithTransportCredentials(transportCredentials))
	if err != nil {
		return nil, fmt.Errorf("failed to create gRPC connection: %w", err)
	}

	return connection, nil
}

func newIdentity(cfg Config) (*identity.X509Identity, error) {
	certificatePEM, err := readFirstFile(cfg.CertPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read certificate file: %w", err)
	}

	certificate, err := identity.CertificateFromPEM(certificatePEM)
	if err != nil {
		return nil, fmt.Errorf("failed to parse certificate file: %w", err)
	}

	id, err := identity.NewX509Identity(cfg.MSPID, certificate)
	if err != nil {
		return nil, fmt.Errorf("failed to create identity: %w", err)
	}

	return id, nil
}

func newSign(cfg Config) (identity.Sign, error) {
	privateKeyPEM, err := readFirstFile(cfg.KeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key file: %w", err)
	}

	privateKey, err := identity.PrivateKeyFromPEM(privateKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key file: %w", err)
	}

	sign, err := identity.NewPrivateKeySign(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create sign function: %w", err)
	}

	return sign, nil
}

func readFirstFile(dirPath string) ([]byte, error) {
	dir, err := os.Open(dirPath)
	if err != nil {
		return nil, err
	}
	defer dir.Close()

	fileNames, err := dir.Readdirnames(1)
	if err != nil {
		return nil, err
	}

	return os.ReadFile(path.Join(dirPath, fileNames[0]))
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func decodeJSON(payload []byte) interface{} {
	if len(payload) == 0 {
		return map[string]string{"result": "ok"}
	}

	var decoded interface{}
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return string(payload)
	}

	return decoded
}

func writeContractError(w http.ResponseWriter, err error) {
	writeJSON(w, http.StatusBadRequest, apiResponse{
		Success: false,
		Message: contractErrorMessage(err),
	})
}

func contractErrorMessage(err error) string {
	var endorseErr *client.EndorseError
	var submitErr *client.SubmitError
	var commitStatusErr *client.CommitStatusError
	var commitErr *client.CommitError

	switch {
	case errors.As(err, &endorseErr):
		return fmt.Sprintf("endorse error for tx %s: %s", endorseErr.TransactionID, endorseErr)
	case errors.As(err, &submitErr):
		return fmt.Sprintf("submit error for tx %s: %s", submitErr.TransactionID, submitErr)
	case errors.As(err, &commitStatusErr):
		return fmt.Sprintf("commit status error for tx %s: %s", commitStatusErr.TransactionID, commitStatusErr)
	case errors.As(err, &commitErr):
		return fmt.Sprintf("commit error for tx %s: %s", commitErr.TransactionID, commitErr)
	}

	statusErr := status.Convert(err)
	details := statusErr.Details()
	if len(details) > 0 {
		for _, detail := range details {
			if gatewayDetail, ok := detail.(*gateway.ErrorDetail); ok {
				return fmt.Sprintf("%s (%s at %s)", gatewayDetail.Message, gatewayDetail.MspId, gatewayDetail.Address)
			}
		}
	}

	return err.Error()
}

func writeJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

func env(key string, defaultValue string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return defaultValue
	}
	return value
}

func floatArg(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}
