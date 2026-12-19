package blockchain

import (
	"context"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// RegisterFile mengirim hash file ke Smart Contract dengan lock nonce per Client.
func (c *Client) RegisterFile(
	privateKeyHex string,
	fileID string,
	fileHash string,
) (string, error) {
	if c == nil || c.Eth == nil || c.Contract == nil {
		return "", fmt.Errorf("blockchain client is not initialized")
	}

	// 1. Validasi alamat kontrak
	if c.ContractAddress == (common.Address{}) {
		return "", fmt.Errorf("invalid contract address")
	}

	// 2. Mengubah private key menjadi ECDSA
	cleanKey := strings.TrimPrefix(strings.TrimSpace(privateKeyHex), "0x")
	privateKey, err := crypto.HexToECDSA(cleanKey)
	if err != nil {
		return "", fmt.Errorf("invalid private key: %w", err)
	}

	// 3. Mengubah File ID menjadi bytes32
	idBytes, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(fileID), "0x"))
	if err != nil || len(idBytes) == 0 || len(idBytes) > 32 {
		return "", fmt.Errorf("invalid file ID")
	}
	fileIDHash := common.BytesToHash(idBytes)

	// 4. Mengubah SHA-256 menjadi bytes32
	hashBytes, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(fileHash), "0x"))
	if err != nil || len(hashBytes) != 32 {
		return "", fmt.Errorf("invalid SHA-256 hash")
	}
	fileHashBytes := common.BytesToHash(hashBytes)

	// Kunci bagian transaksi (nonce + broadcast + mining) agar upload paralel tidak bentrok
	c.LockTx()
	defer c.UnlockTx()

	// 5. Membuat context dengan batas waktu
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Minute,
	)
	defer cancel()

	// 6. Memastikan chain ID Sepolia
	chainID := c.ChainID
	if chainID == nil {
		chainID, err = c.Eth.ChainID(ctx)
		if err != nil {
			return "", fmt.Errorf("failed to get chain ID: %w", err)
		}
	}

	expectedChainID := big.NewInt(SepoliaChainID)
	if chainID.Cmp(expectedChainID) != 0 {
		return "", fmt.Errorf("connected network is not Sepolia")
	}

	// 7. Membuat transaction signer
	auth, err := bind.NewKeyedTransactorWithChainID(
		privateKey,
		chainID,
	)
	if err != nil {
		return "", fmt.Errorf("failed to create transaction signer: %w", err)
	}
	auth.Context = ctx

	// 8. Mengirim transaksi registerFile()
	tx, err := c.Contract.RegisterFile(
		auth,
		[32]byte(fileIDHash),
		[32]byte(fileHashBytes),
	)
	if err != nil {
		return "", fmt.Errorf(
			"failed to send registerFile transaction: %w",
			err,
		)
	}

	fmt.Println("Transaction submitted!")
	fmt.Println("Transaction Hash:", tx.Hash().Hex())

	// 9. Menunggu transaksi masuk blockchain
	receipt, err := bind.WaitMined(ctx, c.Eth, tx)
	if err != nil {
		return tx.Hash().Hex(), fmt.Errorf(
			"transaction submitted but receipt unavailable: %w",
			err,
		)
	}

	// 10. Memastikan transaksi berhasil
	if receipt.Status != types.ReceiptStatusSuccessful {
		return tx.Hash().Hex(), fmt.Errorf("blockchain transaction reverted")
	}

	fmt.Println("Transaction confirmed!")
	fmt.Println("Block Number:", receipt.BlockNumber.String())
	fmt.Println("Gas Used:", receipt.GasUsed)

	return tx.Hash().Hex(), nil
}

// RegisterFileOnSepolia dipertahankan sebagai wrapper untuk kompatibilitas lama.
func RegisterFileOnSepolia(
	client *Client,
	contractAddress string,
	privateKeyHex string,
	fileID string,
	fileHash string,
) (string, error) {
	if client == nil || client.Eth == nil {
		return "", fmt.Errorf("blockchain client is not initialized")
	}
	if !common.IsHexAddress(contractAddress) {
		return "", fmt.Errorf("invalid contract address")
	}

	addr := common.HexToAddress(contractAddress)
	instance, err := NewFileRegistry(addr, client.Eth)
	if err != nil {
		return "", fmt.Errorf("failed to load contract: %w", err)
	}

	wrapped := &Client{
		Eth:             client.Eth,
		Contract:        instance,
		ContractAddress: addr,
		ChainID:         client.ChainID,
	}

	return wrapped.RegisterFile(privateKeyHex, fileID, fileHash)
}
