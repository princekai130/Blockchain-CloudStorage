package models

type File struct {
	ID               string `json:"id"`
	OriginalName     string `json:"original_name"`
	StoredName       string `json:"stored_name"`
	MimeType         string `json:"mime_type"`
	Size             int64  `json:"size"`
	SHA256           string `json:"sha256"`
	CreatedAt        string `json:"created_at"`
	BlockchainTxHash string `json:"blockchain_tx_hash"`
	BlockchainStatus string `json:"blockchain_status"`
}
