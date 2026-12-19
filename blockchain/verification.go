package blockchain

import (
	"context"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
)

func (c *Client) VerifyFile(fileID string, fileHash string) (bool, error) {
	if c == nil || c.Contract == nil {
		return false, fmt.Errorf("blockchain client is not initialized")
	}

	idBytes, err := hex.DecodeString(fileID)
	if err != nil {
		return false, fmt.Errorf("invalid file ID: %w", err)
	}
	if len(idBytes) == 0 || len(idBytes) > 32 {
		return false, fmt.Errorf("file ID must be between 1 and 32 bytes")
	}
	fileIDHash := common.BytesToHash(idBytes)

	hashBytes, err := hex.DecodeString(fileHash)
	if err != nil {
		return false, fmt.Errorf("invalid SHA-256 hash: %w", err)
	}
	if len(hashBytes) != 32 {
		return false, fmt.Errorf("SHA-256 hash must be 32 bytes")
	}
	candidateHash := common.BytesToHash(hashBytes)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	isValid, err := c.Contract.VerifyFile(
		&bind.CallOpts{Context: ctx},
		[32]byte(fileIDHash),
		[32]byte(candidateHash),
	)
	if err != nil {
		return false, fmt.Errorf("failed to verify file on blockchain: %w", err)
	}

	return isValid, nil
}

// Wrapper agar pemanggil lama tetap jalan
func VerifyFileOnSepolia(
	client *Client,
	contractAddress string,
	fileID string,
	fileHash string,
) (bool, error) {
	if client == nil || client.Eth == nil {
		return false, fmt.Errorf("blockchain client is not initialized")
	}
	if !common.IsHexAddress(contractAddress) {
		return false, fmt.Errorf("invalid contract address")
	}

	addr := common.HexToAddress(contractAddress)
	instance, err := NewFileRegistry(addr, client.Eth)
	if err != nil {
		return false, fmt.Errorf("failed to initialize smart contract: %w", err)
	}

	bcClient := &Client{
		Eth:             client.Eth,
		Contract:        instance,
		ContractAddress: addr,
		ChainID:         client.ChainID,
	}

	return bcClient.VerifyFile(fileID, fileHash)
}
