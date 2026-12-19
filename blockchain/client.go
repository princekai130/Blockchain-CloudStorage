package blockchain

import (
	"context"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

const SepoliaChainID = 11155111

type Client struct {
	Eth             *ethclient.Client
	Contract        *FileRegistry
	ContractAddress common.Address
	ChainID         *big.Int
	mu              sync.Mutex
}

func ConnectSepolia(rpcURL string) (*ethclient.Client, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	client, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect Ethereum: %w", err)
	}

	chainID, err := client.ChainID(ctx)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to get chain ID: %w", err)
	}

	expectedChainID := big.NewInt(SepoliaChainID)
	if chainID.Cmp(expectedChainID) != 0 {
		client.Close()
		return nil, fmt.Errorf(
			"wrong network: expected Sepolia (11155111), got %s",
			chainID.String(),
		)
	}

	fmt.Println("Connected to Ethereum Sepolia!")
	fmt.Println("Chain ID:", chainID.String())

	return client, nil
}

func NewClient(rpcURL, contractAddress string) (*Client, error) {
	if !common.IsHexAddress(contractAddress) {
		return nil, fmt.Errorf("invalid contract address: %s", contractAddress)
	}

	ethClient, err := ConnectSepolia(rpcURL)
	if err != nil {
		return nil, err
	}

	addr := common.HexToAddress(contractAddress)
	contract, err := NewFileRegistry(addr, ethClient)
	if err != nil {
		ethClient.Close()
		return nil, fmt.Errorf("failed to initialize FileRegistry contract: %w", err)
	}

	return &Client{
		Eth:             ethClient,
		Contract:        contract,
		ContractAddress: addr,
		ChainID:         big.NewInt(SepoliaChainID),
	}, nil
}

func (c *Client) Close() {
	if c != nil && c.Eth != nil {
		c.Eth.Close()
	}
}

func (c *Client) LockTx() {
	if c != nil {
		c.mu.Lock()
	}
}

func (c *Client) UnlockTx() {
	if c != nil {
		c.mu.Unlock()
	}
}
