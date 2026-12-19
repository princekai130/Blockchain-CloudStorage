package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"blockvault/blockchain"
)

func main() {

	rpcURL := os.Getenv("SEPOLIA_RPC_URL")
	address := os.Getenv("CONTRACT_ADDRESS")

	if rpcURL == "" || !common.IsHexAddress(address) {
		log.Fatal("RPC URL or contract address is invalid")
	}

	client, err := blockchain.ConnectSepolia(rpcURL)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	contractAddress := common.HexToAddress(address)

	code, err := client.CodeAt(
		ctx,
		contractAddress,
		nil,
	)
	if err != nil {
		log.Fatal("Failed to retrieve contract code:", err)
	}

	if len(code) == 0 {
		log.Fatal("No contract code found at this address")
	}

	fmt.Println("Contract found on Ethereum Sepolia!")
	fmt.Println("Contract Address:", contractAddress.Hex())
	fmt.Printf("Contract Code Size: %d bytes\n", len(code))
}
