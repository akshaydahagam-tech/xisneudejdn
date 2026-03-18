package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// SmartContract provides functions for managing Assets
type SmartContract struct {
	contractapi.Contract
}

// Asset describes the main asset structure stored in the ledger
type Asset struct {
	DealerID    string  `json:"DEALERID"`
	MSISDN      string  `json:"MSISDN"`
	MPIN        string  `json:"MPIN"`
	Balance     float64 `json:"BALANCE"`
	Status      string  `json:"STATUS"`
	TransAmount float64 `json:"TRANSAMOUNT"`
	TransType   string  `json:"TRANSTYPE"`
	Remarks     string  `json:"REMARKS"`
}

// HistoryQueryResult holds a single history entry for an asset
type HistoryQueryResult struct {
	TxID      string `json:"txId"`
	Timestamp string `json:"timestamp"`
	IsDelete  bool   `json:"isDelete"`
	Asset     *Asset `json:"asset,omitempty"`
}

// CreateAsset stores a new asset in the world state
func (s *SmartContract) CreateAsset(
	ctx contractapi.TransactionContextInterface,
	dealerID string,
	msisdn string,
	mpin string,
	balance float64,
	status string,
	transAmount float64,
	transType string,
	remarks string,
) error {

	exists, err := s.AssetExists(ctx, dealerID)
	if err != nil {
		return fmt.Errorf("failed to check asset existence: %v", err)
	}
	if exists {
		return fmt.Errorf("asset with DealerID %s already exists", dealerID)
	}

	asset := Asset{
		DealerID:    dealerID,
		MSISDN:      msisdn,
		MPIN:        mpin,
		Balance:     balance,
		Status:      status,
		TransAmount: transAmount,
		TransType:   transType,
		Remarks:     remarks,
	}

	assetJSON, err := json.Marshal(asset)
	if err != nil {
		return fmt.Errorf("failed to marshal asset: %v", err)
	}

	err = ctx.GetStub().PutState(dealerID, assetJSON)
	if err != nil {
		return fmt.Errorf("failed to put asset into world state: %v", err)
	}

	return nil
}

// ReadAsset retrieves an asset from the world state by DealerID
func (s *SmartContract) ReadAsset(
	ctx contractapi.TransactionContextInterface,
	dealerID string,
) (*Asset, error) {

	assetJSON, err := ctx.GetStub().GetState(dealerID)
	if err != nil {
		return nil, fmt.Errorf("failed to read asset from world state: %v", err)
	}
	if assetJSON == nil {
		return nil, fmt.Errorf("asset with DealerID %s does not exist", dealerID)
	}

	var asset Asset
	err = json.Unmarshal(assetJSON, &asset)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal asset JSON: %v", err)
	}

	return &asset, nil
}

// UpdateAsset updates an existing asset in the world state
func (s *SmartContract) UpdateAsset(
	ctx contractapi.TransactionContextInterface,
	dealerID string,
	msisdn string,
	mpin string,
	balance float64,
	status string,
	transAmount float64,
	transType string,
	remarks string,
) error {

	exists, err := s.AssetExists(ctx, dealerID)
	if err != nil {
		return fmt.Errorf("failed to check asset existence: %v", err)
	}
	if !exists {
		return fmt.Errorf("asset with DealerID %s does not exist", dealerID)
	}

	updatedAsset := Asset{
		DealerID:    dealerID,
		MSISDN:      msisdn,
		MPIN:        mpin,
		Balance:     balance,
		Status:      status,
		TransAmount: transAmount,
		TransType:   transType,
		Remarks:     remarks,
	}

	assetJSON, err := json.Marshal(updatedAsset)
	if err != nil {
		return fmt.Errorf("failed to marshal updated asset: %v", err)
	}

	err = ctx.GetStub().PutState(dealerID, assetJSON)
	if err != nil {
		return fmt.Errorf("failed to update asset in world state: %v", err)
	}

	return nil
}

// DeleteAsset removes an asset from the world state
func (s *SmartContract) DeleteAsset(
	ctx contractapi.TransactionContextInterface,
	dealerID string,
) error {

	exists, err := s.AssetExists(ctx, dealerID)
	if err != nil {
		return fmt.Errorf("failed to check asset existence: %v", err)
	}
	if !exists {
		return fmt.Errorf("asset with DealerID %s does not exist", dealerID)
	}

	err = ctx.GetStub().DelState(dealerID)
	if err != nil {
		return fmt.Errorf("failed to delete asset from world state: %v", err)
	}

	return nil
}

// AssetExists checks whether an asset with the given DealerID exists
func (s *SmartContract) AssetExists(
	ctx contractapi.TransactionContextInterface,
	dealerID string,
) (bool, error) {

	assetJSON, err := ctx.GetStub().GetState(dealerID)
	if err != nil {
		return false, fmt.Errorf("failed to read from world state: %v", err)
	}

	return assetJSON != nil, nil
}

// GetAllAssets returns all assets currently stored in the world state
func (s *SmartContract) GetAllAssets(
	ctx contractapi.TransactionContextInterface,
) ([]*Asset, error) {

	resultsIterator, err := ctx.GetStub().GetStateByRange("", "")
	if err != nil {
		return nil, fmt.Errorf("failed to get all assets: %v", err)
	}
	defer resultsIterator.Close()

	var assets []*Asset

	for resultsIterator.HasNext() {
		queryResponse, err := resultsIterator.Next()
		if err != nil {
			return nil, fmt.Errorf("failed to iterate assets: %v", err)
		}

		var asset Asset
		err = json.Unmarshal(queryResponse.Value, &asset)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal asset: %v", err)
		}

		assets = append(assets, &asset)
	}

	return assets, nil
}

// GetAssetHistory retrieves the full transaction history for a given DealerID
func (s *SmartContract) GetAssetHistory(
	ctx contractapi.TransactionContextInterface,
	dealerID string,
) ([]*HistoryQueryResult, error) {

	historyIterator, err := ctx.GetStub().GetHistoryForKey(dealerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get history for DealerID %s: %v", dealerID, err)
	}
	defer historyIterator.Close()

	var history []*HistoryQueryResult

	for historyIterator.HasNext() {
		entry, err := historyIterator.Next()
		if err != nil {
			return nil, fmt.Errorf("failed to iterate history: %v", err)
		}

		result := &HistoryQueryResult{
			TxID:      entry.TxId,
			Timestamp: time.Unix(entry.Timestamp.Seconds, int64(entry.Timestamp.Nanos)).UTC().Format(time.RFC3339),
			IsDelete:  entry.IsDelete,
		}

		if !entry.IsDelete && entry.Value != nil {
			var asset Asset
			err = json.Unmarshal(entry.Value, &asset)
			if err != nil {
				return nil, fmt.Errorf("failed to unmarshal asset from history: %v", err)
			}
			result.Asset = &asset
		}

		history = append(history, result)
	}

	return history, nil
}

// InitLedger populates the ledger with sample assets for testing
func (s *SmartContract) InitLedger(ctx contractapi.TransactionContextInterface) error {

	assets := []Asset{
		{
			DealerID:    "DEALER001",
			MSISDN:      "9876543210",
			MPIN:        "1234",
			Balance:     50000.00,
			Status:      "ACTIVE",
			TransAmount: 1000.00,
			TransType:   "CREDIT",
			Remarks:     "Initial deposit",
		},
		{
			DealerID:    "DEALER002",
			MSISDN:      "9123456789",
			MPIN:        "5678",
			Balance:     75000.00,
			Status:      "ACTIVE",
			TransAmount: 2500.00,
			TransType:   "DEBIT",
			Remarks:     "Purchase transaction",
		},
		{
			DealerID:    "DEALER003",
			MSISDN:      "9988776655",
			MPIN:        "9012",
			Balance:     10000.00,
			Status:      "INACTIVE",
			TransAmount: 500.00,
			TransType:   "CREDIT",
			Remarks:     "Account activation pending",
		},
	}

	for _, asset := range assets {
		assetJSON, err := json.Marshal(asset)
		if err != nil {
			return fmt.Errorf("failed to marshal asset %s: %v", asset.DealerID, err)
		}
		err = ctx.GetStub().PutState(asset.DealerID, assetJSON)
		if err != nil {
			return fmt.Errorf("failed to put asset %s into ledger: %v", asset.DealerID, err)
		}
	}

	return nil
}

func main() {
	chaincode, err := contractapi.NewChaincode(&SmartContract{})
	if err != nil {
		log.Panicf("Error creating asset-transfer chaincode: %v", err)
	}

	if err := chaincode.Start(); err != nil {
		log.Panicf("Error starting asset-transfer chaincode: %v", err)
	}
}
