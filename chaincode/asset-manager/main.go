package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

type SmartContract struct {
	contractapi.Contract
}

type Asset struct {
	DealerID    string  `json:"dealerID"`
	MSISDN      string  `json:"msisdn"`
	MPIN        string  `json:"mpin"`
	Balance     float64 `json:"balance"`
	Status      string  `json:"status"`
	TransAmount float64 `json:"transAmount"`
	TransType   string  `json:"transType"`
	Remarks     string  `json:"remarks"`
	Owner       string  `json:"owner"`
}

type HistoryRecord struct {
	TxID      string `json:"txId"`
	Timestamp string `json:"timestamp"`
	IsDelete  bool   `json:"isDelete"`
	Record    *Asset `json:"record,omitempty"`
}

func (s *SmartContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
	assets := []Asset{
		{
			DealerID:    "D001",
			MSISDN:      "9000011111",
			MPIN:        "1111",
			Balance:     1000,
			Status:      "active",
			TransAmount: 0,
			TransType:   "init",
			Remarks:     "seed account",
			Owner:       "Tomoko",
		},
		{
			DealerID:    "D002",
			MSISDN:      "9000022222",
			MPIN:        "2222",
			Balance:     2500,
			Status:      "active",
			TransAmount: 0,
			TransType:   "init",
			Remarks:     "seed account",
			Owner:       "Brad",
		},
		{
			DealerID:    "D003",
			MSISDN:      "9000033333",
			MPIN:        "3333",
			Balance:     3000,
			Status:      "inactive",
			TransAmount: 0,
			TransType:   "init",
			Remarks:     "seed account",
			Owner:       "Jin Soo",
		},
	}

	for _, asset := range assets {
		assetBytes, err := json.Marshal(asset)
		if err != nil {
			return fmt.Errorf("failed to marshal seed asset %s: %w", asset.DealerID, err)
		}

		if err := ctx.GetStub().PutState(asset.DealerID, assetBytes); err != nil {
			return fmt.Errorf("failed to put seed asset %s: %w", asset.DealerID, err)
		}
	}

	return nil
}

func (s *SmartContract) CreateAsset(
	ctx contractapi.TransactionContextInterface,
	dealerID string,
	msisdn string,
	mpin string,
	initialBalance float64,
	status string,
	owner string,
) error {
	exists, err := s.AssetExists(ctx, dealerID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("asset %s already exists", dealerID)
	}
	if initialBalance < 0 {
		return fmt.Errorf("initial balance cannot be negative")
	}

	asset := Asset{
		DealerID:    dealerID,
		MSISDN:      msisdn,
		MPIN:        mpin,
		Balance:     initialBalance,
		Status:      status,
		TransAmount: 0,
		TransType:   "create",
		Remarks:     "asset created",
		Owner:       owner,
	}

	assetBytes, err := json.Marshal(asset)
	if err != nil {
		return fmt.Errorf("failed to marshal asset: %w", err)
	}

	if err := ctx.GetStub().PutState(dealerID, assetBytes); err != nil {
		return fmt.Errorf("failed to create asset %s: %w", dealerID, err)
	}

	return nil
}

func (s *SmartContract) UpdateAsset(
	ctx contractapi.TransactionContextInterface,
	dealerID string,
	newBalance float64,
	newStatus string,
	transAmount float64,
	transType string,
	remarks string,
) error {
	asset, err := s.ReadAsset(ctx, dealerID)
	if err != nil {
		return err
	}

	if newBalance < 0 {
		return fmt.Errorf("new balance cannot be negative")
	}

	asset.Balance = newBalance
	asset.Status = newStatus
	asset.TransAmount = transAmount
	asset.TransType = transType
	asset.Remarks = remarks

	assetBytes, err := json.Marshal(asset)
	if err != nil {
		return fmt.Errorf("failed to marshal updated asset: %w", err)
	}

	if err := ctx.GetStub().PutState(dealerID, assetBytes); err != nil {
		return fmt.Errorf("failed to update asset %s: %w", dealerID, err)
	}

	return nil
}

func (s *SmartContract) ReadAsset(ctx contractapi.TransactionContextInterface, dealerID string) (*Asset, error) {
	assetBytes, err := ctx.GetStub().GetState(dealerID)
	if err != nil {
		return nil, fmt.Errorf("failed to read asset %s: %w", dealerID, err)
	}
	if assetBytes == nil {
		return nil, fmt.Errorf("asset %s does not exist", dealerID)
	}

	var asset Asset
	if err := json.Unmarshal(assetBytes, &asset); err != nil {
		return nil, fmt.Errorf("failed to unmarshal asset %s: %w", dealerID, err)
	}

	return &asset, nil
}

func (s *SmartContract) AssetExists(ctx contractapi.TransactionContextInterface, dealerID string) (bool, error) {
	assetBytes, err := ctx.GetStub().GetState(dealerID)
	if err != nil {
		return false, fmt.Errorf("failed to check asset existence %s: %w", dealerID, err)
	}
	return assetBytes != nil, nil
}

func (s *SmartContract) GetAllAssets(ctx contractapi.TransactionContextInterface) ([]*Asset, error) {
	resultsIterator, err := ctx.GetStub().GetStateByRange("", "")
	if err != nil {
		return nil, fmt.Errorf("failed to get world state iterator: %w", err)
	}
	defer resultsIterator.Close()

	var assets []*Asset
	for resultsIterator.HasNext() {
		queryResponse, err := resultsIterator.Next()
		if err != nil {
			return nil, fmt.Errorf("failed to iterate world state: %w", err)
		}

		var asset Asset
		if err := json.Unmarshal(queryResponse.Value, &asset); err != nil {
			return nil, fmt.Errorf("failed to unmarshal world state asset: %w", err)
		}

		assets = append(assets, &asset)
	}

	return assets, nil
}

func (s *SmartContract) GetAssetHistory(ctx contractapi.TransactionContextInterface, dealerID string) ([]HistoryRecord, error) {
	resultsIterator, err := ctx.GetStub().GetHistoryForKey(dealerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get history for %s: %w", dealerID, err)
	}
	defer resultsIterator.Close()

	records := make([]HistoryRecord, 0)
	for resultsIterator.HasNext() {
		historyResponse, err := resultsIterator.Next()
		if err != nil {
			return nil, fmt.Errorf("failed to iterate history for %s: %w", dealerID, err)
		}

		record := HistoryRecord{
			TxID:      historyResponse.TxId,
			Timestamp: time.Unix(historyResponse.Timestamp.Seconds, int64(historyResponse.Timestamp.Nanos)).UTC().Format(time.RFC3339Nano),
			IsDelete:  historyResponse.IsDelete,
		}

		if !historyResponse.IsDelete && len(historyResponse.Value) > 0 {
			var asset Asset
			if err := json.Unmarshal(historyResponse.Value, &asset); err != nil {
				return nil, fmt.Errorf("failed to unmarshal history record for %s: %w", dealerID, err)
			}
			record.Record = &asset
		}

		records = append(records, record)
	}

	return records, nil
}

func main() {
	assetChaincode, err := contractapi.NewChaincode(&SmartContract{})
	if err != nil {
		panic(fmt.Errorf("failed to create chaincode: %w", err))
	}

	if err := assetChaincode.Start(); err != nil {
		panic(fmt.Errorf("failed to start chaincode: %w", err))
	}
}
