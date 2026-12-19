# BlockVault — Blockchain-Backed Cloud Storage Integrity System

BlockVault is a prototype cloud storage application that combines local file storage, relational metadata management, and Ethereum smart contracts (Sepolia Testnet) to ensure tamper-evident file integrity verification.

Built with **Go (Golang)**, **Solidity**, and **SQLite**, the system computes SHA-256 cryptographic hashes upon upload, stores file metadata locally, and anchors the hashes immutably on-chain via `go-ethereum` and `abigen` bindings.

---

## Key Features

- **File Upload & Hashing:** Computes SHA-256 checksums for uploaded files and stores raw files in local storage.
- **On-Chain Registration:** Anchors file hashes to the `FileRegistry.sol` smart contract on the Ethereum Sepolia testnet and records the resulting `tx_hash`.
- **Three-Way Integrity Verification:** Cross-checks the current local file hash, the SQLite metadata record, and the immutable on-chain hash to detect local tampering or database mismatches.
- **Web Dashboard & History:** Includes server-rendered Go HTML templates for uploading files, viewing file details, running integrity checks, and browsing transaction history with Sepolia Etherscan links.
- **Light / Dark Mode UI:** Built-in theme toggle across dashboard views.

---

## Tech Stack

| Layer | Technology |
| :--- | :--- |
| **Backend & Web UI** | Go (Golang), Go HTML Templates |
| **Database** | SQLite |
| **Smart Contract** | Solidity (`FileRegistry.sol`), Remix IDE |
| **Blockchain Integration** | `go-ethereum` (`ethclient`), `abigen` Go Bindings |
| **Network** | Ethereum Sepolia Testnet |

---

## Architecture & Core Flows

### 1. Upload & On-Chain Registration (`POST /files`)
1. Receive file upload, compute its **SHA-256** hash, and save the file to local storage.
2. Insert a metadata record into SQLite with status `pending_tx` (ensuring files are not lost if the RPC is slow).
3. Send the hash to `FileRegistry.sol` on Sepolia via the `abigen` binding (with nonce mutex locking to prevent concurrency collisions).
4. Update the SQLite record with the `tx_hash` and status `confirmed` (or `failed` if the transaction reverts/errors).

### 2. Integrity Verification (`GET /files/{id}/verify`)
1. Fetch stored metadata (`stored_sha256`, `file_path`, `tx_hash`) from SQLite.
2. Recompute the actual SHA-256 hash (`current_sha256`) from the file on disk.
3. Read the immutable hash (`chain_sha256`) from the Sepolia smart contract.
4. Compare all three hashes and return the status:
   - `valid` — `current_sha256 == stored_sha256 == chain_sha256`
   - `tampered_local` — `current_sha256 != stored_sha256` (file on disk was modified)
   - `mismatch_chain` — `stored_sha256 != chain_sha256` (database record does not match the smart contract)

---

## Project Structure

```text
blockvault/
├── blockchain/       # Ethereum client, abigen bindings, tx locking & verification
├── cmd/checkchain/   # CLI helper for checking on-chain state
├── contracts/        # FileRegistry.sol, ABI, and bytecode
├── database/         # SQLite connection and schema management
├── handlers/         # REST API endpoints and web page handlers
├── models/           # Data models
├── storage/uploads/  # Local file storage
├── web/              # Embedded Go HTML templates (dashboard, detail, transactions)
├── deployment.json   # Contract deployment metadata
└── main.go           # Application entry point
```

---

## Getting Started (Local Development)

### Prerequisites
- [Go](https://go.dev/) installed
- An Ethereum Sepolia RPC endpoint (e.g., Alchemy) and a development wallet funded with Sepolia ETH

### Environment Variables
Create a `.env` file in the root directory (do **not** commit this file to version control):

```env
RPC_URL=your_sepolia_rpc_url
PRIVATE_KEY=your_development_wallet_private_key
CONTRACT_ADDRESS=your_deployed_contract_address
```

### Run the Application
```bash
go mod tidy
go run .
```

## Development Roadmap
- [x] Stage 1 — Smart Contract: Created FileRegistry.sol and tested on Remix VM.   
- [x] Stage 2 — Sepolia Deployment: Configured dev wallet, RPC endpoint, and deployed the contract to Ethereum Sepolia.   
- [x] Stage 3 — Go Backend: Built REST API (GET, POST, DELETE), SHA-256 hashing, local storage, and SQLite metadata persistence.   
- [x] Stage 4 — Blockchain Integration: Integrated go-ethereum and abigen bindings, implemented pending_tx → confirmed/failed flow, nonce mutex locking, and on-chain verification.   
- [x] Stage 5 — Frontend UI: Built dashboard, file upload, detail view, integrity check UI, and transaction history with Etherscan links.   
- [x] Stage 6 — Testing & Documentation: Verified normal uploads, 1-byte local tampering detection, and Etherscan transaction history.

## Security Note
Sensitive credentials (.env, API keys, and wallet private keys) are intentionally excluded from this repository. Always use dedicated testnet wallets for development purposes.
