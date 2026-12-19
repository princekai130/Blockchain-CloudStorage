package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"blockvault/blockchain"
	"blockvault/models"
)

const MaxUploadSize = 10 << 20 // 10 MB

type FileHandler struct {
	DB              *sql.DB
	StorageDir      string
	Blockchain      *blockchain.Client
	ContractAddress string
	PrivateKey      string
}

func NewFileHandler(
	db *sql.DB,
	storageDir string,
	bcClient *blockchain.Client,
	contractAddress string,
	privateKey string,
) *FileHandler {

	return &FileHandler{
		DB:              db,
		StorageDir:      storageDir,
		Blockchain:      bcClient,
		ContractAddress: contractAddress,
		PrivateKey:      privateKey,
	}
}

// Membuat ID unik untuk file
func generateFileID() (string, error) {
	bytes := make([]byte, 16)

	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes), nil
}

// Mengirim response JSON
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// Mengirim response error
func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{
		"error": message,
	})
}

// Routing upload dan daftar file
func (h *FileHandler) Files(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodPost:
		h.UploadFile(w, r)

	case http.MethodGet:
		h.GetFiles(w, r)

	default:
		w.Header().Set("Allow", "GET, POST")
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// 1. Upload file
func (h *FileHandler) UploadFile(w http.ResponseWriter, r *http.Request) {

	// Membatasi ukuran request
	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadSize+(1<<20))

	// Membaca multipart form
	err := r.ParseMultipartForm(2 << 20)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid upload or file too large")
		return
	}

	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	// Mengambil file dari field bernama "file"
	file, header, err := r.FormFile("file")
	if err != nil {
		respondError(w, http.StatusBadRequest, "File is required")
		return
	}
	defer file.Close()

	if header.Size <= 0 || header.Size > MaxUploadSize {
		respondError(w, http.StatusBadRequest, "File must be between 1 byte and 10 MB")
		return
	}

	// Menghasilkan ID unik
	fileID, err := generateFileID()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to generate file ID")
		return
	}

	// Nama file asli
	originalName := filepath.Base(header.Filename)

	if originalName == "." || originalName == "" {
		respondError(w, http.StatusBadRequest, "Invalid filename")
		return
	}

	// Membuat folder storage
	if err := os.MkdirAll(h.StorageDir, 0755); err != nil {
		respondError(w, http.StatusInternalServerError, "Storage unavailable")
		return
	}

	// File disimpan menggunakan ID, bukan nama asli
	storedName := fileID

	filePath := filepath.Join(h.StorageDir, storedName)

	dst, err := os.OpenFile(
		filePath,
		os.O_CREATE|os.O_EXCL|os.O_WRONLY,
		0600,
	)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to create stored file")
		return
	}

	// Menghitung SHA-256 sambil menyimpan file
	hash := sha256.New()

	size, copyErr := io.Copy(
		io.MultiWriter(dst, hash),
		io.LimitReader(file, MaxUploadSize+1),
	)

	closeErr := dst.Close()

	if copyErr != nil || closeErr != nil || size > MaxUploadSize {
		os.Remove(filePath)
		respondError(w, http.StatusBadRequest, "Failed to save file or file too large")
		return
	}

	sha256Hash := hex.EncodeToString(hash.Sum(nil))
	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	createdAt := time.Now().UTC().Format(time.RFC3339)

	// 1. Insert metadata awal ke SQLite (status pending_tx)
	insertQuery := `
	INSERT INTO files (
		id, original_name, stored_name,
		mime_type, size, sha256, created_at,
		blockchain_tx_hash, blockchain_status
	)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err = h.DB.Exec(
		insertQuery,
		fileID,
		originalName,
		storedName,
		mimeType,
		size,
		sha256Hash,
		createdAt,
		"",
		"pending_tx",
	)
	if err != nil {
		os.Remove(filePath)
		respondError(w, http.StatusInternalServerError, "Failed to save metadata")
		return
	}

	// 2. Kirim transaksi ke Ethereum Sepolia
	txHash, err := h.Blockchain.RegisterFile(
		h.PrivateKey,
		fileID,
		sha256Hash,
	)

	if err != nil {
		_, _ = h.DB.Exec(
			`UPDATE files SET blockchain_status = ? WHERE id = ?`,
			"failed",
			fileID,
		)
		respondError(
			w,
			http.StatusBadGateway,
			"Blockchain registration failed: "+err.Error(),
		)
		return
	}

	// 3. Update tx_hash & status confirmed di SQLite
	_, err = h.DB.Exec(
		`UPDATE files SET blockchain_tx_hash = ?, blockchain_status = ? WHERE id = ?`,
		txHash,
		"confirmed",
		fileID,
	)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to update blockchain tx hash")
		return
	}

	result := models.File{
		ID:               fileID,
		OriginalName:     originalName,
		StoredName:       storedName,
		MimeType:         mimeType,
		Size:             size,
		SHA256:           sha256Hash,
		CreatedAt:        createdAt,
		BlockchainTxHash: txHash,
		BlockchainStatus: "confirmed",
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "File uploaded successfully",
		"data":    result,
	})
}

// 2. Mengambil seluruh metadata file
func (h *FileHandler) GetFiles(w http.ResponseWriter, r *http.Request) {

	query := `
	SELECT id, original_name, stored_name,
	       mime_type, size, sha256, created_at,
		   blockchain_tx_hash, blockchain_status
	FROM files
	ORDER BY created_at DESC
	`

	rows, err := h.DB.Query(query)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to retrieve files")
		return
	}
	defer rows.Close()

	files := make([]models.File, 0)

	for rows.Next() {

		var file models.File

		err := rows.Scan(
			&file.ID,
			&file.OriginalName,
			&file.StoredName,
			&file.MimeType,
			&file.Size,
			&file.SHA256,
			&file.CreatedAt,
			&file.BlockchainTxHash,
			&file.BlockchainStatus,
		)

		if err != nil {
			respondError(w, http.StatusInternalServerError, "Failed to read file metadata")
			return
		}

		files = append(files, file)
	}

	if err := rows.Err(); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to read database rows")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"total": len(files),
		"data":  files,
	})
}

// 3. Mengambil metadata satu file atau menghapus file
func (h *FileHandler) FileByID(w http.ResponseWriter, r *http.Request) {

	path := strings.TrimPrefix(r.URL.Path, "/api/files/")
	parts := strings.Split(path, "/")

	if len(parts) == 2 && parts[1] == "verify" {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		h.VerifyFile(w, parts[0])
		return
	}

	if len(parts) != 1 || parts[0] == "" {
		respondError(w, http.StatusBadRequest, "Invalid file ID")
		return
	}

	id := parts[0]

	switch r.Method {
	case http.MethodGet:
		h.GetFileByID(w, id)

	case http.MethodDelete:
		h.DeleteFile(w, id)

	default:
		w.Header().Set("Allow", "GET, DELETE")
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// Mengambil metadata berdasarkan ID
func (h *FileHandler) GetFileByID(w http.ResponseWriter, id string) {

	var file models.File

	query := `
    SELECT id, original_name, stored_name,
           mime_type, size, sha256, created_at,
           blockchain_tx_hash, blockchain_status
    FROM files
    WHERE id = ?
    `

	err := h.DB.QueryRow(query, id).Scan(
		&file.ID,
		&file.OriginalName,
		&file.StoredName,
		&file.MimeType,
		&file.Size,
		&file.SHA256,
		&file.CreatedAt,
		&file.BlockchainTxHash,
		&file.BlockchainStatus,
	)

	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "File not found")
		return
	}

	if err != nil {
		respondError(w, http.StatusInternalServerError, "Database error")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"data": file,
	})
}

// Menghapus file dan metadata
func (h *FileHandler) DeleteFile(w http.ResponseWriter, id string) {

	var storedName string

	err := h.DB.QueryRow(
		"SELECT stored_name FROM files WHERE id = ?",
		id,
	).Scan(&storedName)

	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "File not found")
		return
	}

	if err != nil {
		respondError(w, http.StatusInternalServerError, "Database error")
		return
	}

	// Nama penyimpanan dibuat oleh server sendiri
	filePath := filepath.Join(h.StorageDir, storedName)

	// Menghapus file fisik
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		respondError(w, http.StatusInternalServerError, "Failed to delete stored file")
		return
	}

	// Menghapus metadata dari database
	_, err = h.DB.Exec(
		"DELETE FROM files WHERE id = ?",
		id,
	)

	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to delete metadata")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"message": fmt.Sprintf("File %s deleted successfully", id),
	})
}

// 4. Memverifikasi integritas file melalui blockchain
func (h *FileHandler) VerifyFile(w http.ResponseWriter, id string) {
	var storedName string
	var originalHash string
	var txHash string
	var txStatus string

	err := h.DB.QueryRow(
		`SELECT stored_name, sha256, blockchain_tx_hash, blockchain_status
		 FROM files WHERE id = ?`,
		id,
	).Scan(&storedName, &originalHash, &txHash, &txStatus)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "File not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Database error")
		return
	}

	filePath := filepath.Join(h.StorageDir, storedName)
	file, err := os.Open(filePath)
	if err != nil {
		respondError(w, http.StatusNotFound, "Stored file not found")
		return
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to calculate file hash")
		return
	}

	currentHash := strings.ToLower(hex.EncodeToString(hasher.Sum(nil)))
	originalHashNorm := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(originalHash), "0x"))
	cleanID := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(id), "0x"))

	var isValid bool
	var chainErr string
	if h.Blockchain == nil {
		respondError(w, http.StatusInternalServerError, "Blockchain client not initialized")
		return
	}

	validOnChain, err := h.Blockchain.VerifyFile(cleanID, currentHash)
	if err != nil {
		chainErr = err.Error()
	} else {
		isValid = validOnChain
	}

	dbMatch := currentHash == originalHashNorm

	status := "invalid_on_chain"
	message := "File hash does not match blockchain record"
	switch {
	case chainErr != "":
		status = "verification_error"
		message = "Blockchain verification error: " + chainErr
	case isValid && dbMatch:
		status = "valid"
		message = "File integrity verified on blockchain and database"
	case !isValid && !dbMatch:
		status = "tampered_local"
		message = "File content was modified compared to original record"
	case isValid && !dbMatch:
		status = "db_chain_mismatch"
		message = "Blockchain matches current file, but SQLite metadata differs"
	}

	httpStatus := http.StatusOK
	if status == "verification_error" {
		httpStatus = http.StatusBadGateway
	}

	respondJSON(w, httpStatus, map[string]interface{}{
		"message":             message,
		"file_id":             id,
		"blockchain_tx_hash":  txHash,
		"blockchain_status":   txStatus,
		"original_sha256":     originalHashNorm,
		"current_sha256":      currentHash,
		"database_match":      dbMatch,
		"blockchain_verified": isValid,
		"integrity_status":    status,
	})
}

type VerifyResult struct {
	Message            string `json:"message"`
	FileID             string `json:"file_id"`
	BlockchainTxHash   string `json:"blockchain_tx_hash"`
	BlockchainStatus   string `json:"blockchain_status"`
	OriginalSHA256     string `json:"original_sha256"`
	CurrentSHA256      string `json:"current_sha256"`
	DatabaseMatch      bool   `json:"database_match"`
	BlockchainVerified bool   `json:"blockchain_verified"`
	IntegrityStatus    string `json:"integrity_status"`
	ChainError         string `json:"chain_error,omitempty"`
}

func (h *FileHandler) SaveAndRegisterFile(
	src io.Reader,
	originalFilename string,
	contentType string,
	sizeHint int64,
) (models.File, string, int, error) {
	if sizeHint <= 0 || sizeHint > MaxUploadSize {
		return models.File{}, "", http.StatusBadRequest, fmt.Errorf("file must be between 1 byte and 10 MB")
	}

	fileID, err := generateFileID()
	if err != nil {
		return models.File{}, "", http.StatusInternalServerError, fmt.Errorf("failed to generate file ID")
	}

	originalName := filepath.Base(originalFilename)
	if originalName == "." || originalName == "" {
		return models.File{}, "", http.StatusBadRequest, fmt.Errorf("invalid filename")
	}

	if err := os.MkdirAll(h.StorageDir, 0755); err != nil {
		return models.File{}, "", http.StatusInternalServerError, fmt.Errorf("storage unavailable")
	}

	storedName := fileID
	filePath := filepath.Join(h.StorageDir, storedName)

	dst, err := os.OpenFile(filePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return models.File{}, "", http.StatusInternalServerError, fmt.Errorf("failed to create stored file")
	}

	hasher := sha256.New()
	size, copyErr := io.Copy(io.MultiWriter(dst, hasher), io.LimitReader(src, MaxUploadSize+1))
	closeErr := dst.Close()

	if copyErr != nil || closeErr != nil || size <= 0 || size > MaxUploadSize {
		_ = os.Remove(filePath)
		return models.File{}, "", http.StatusBadRequest, fmt.Errorf("failed to save file or file too large")
	}

	sha256Hash := hex.EncodeToString(hasher.Sum(nil))
	mimeType := contentType
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	createdAt := time.Now().UTC().Format(time.RFC3339)

	// 1. Insert metadata awal ke SQLite (pending_tx)
	_, err = h.DB.Exec(`
		INSERT INTO files (
			id, original_name, stored_name,
			mime_type, size, sha256, created_at,
			blockchain_tx_hash, blockchain_status
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, fileID, originalName, storedName, mimeType, size, sha256Hash, createdAt, "", "pending_tx")
	if err != nil {
		_ = os.Remove(filePath)
		return models.File{}, "", http.StatusInternalServerError, fmt.Errorf("failed to save metadata")
	}

	// 2. Kirim transaksi ke Ethereum Sepolia (dengan mutex di Client)
	if h.Blockchain == nil {
		_, _ = h.DB.Exec(`UPDATE files SET blockchain_status = ? WHERE id = ?`, "failed", fileID)
		return models.File{}, "", http.StatusInternalServerError, fmt.Errorf("blockchain client not initialized")
	}

	txHash, err := h.Blockchain.RegisterFile(h.PrivateKey, fileID, sha256Hash)
	if err != nil {
		_, _ = h.DB.Exec(`UPDATE files SET blockchain_status = ? WHERE id = ?`, "failed", fileID)
		return models.File{}, "", http.StatusBadGateway, fmt.Errorf("blockchain registration failed: %w", err)
	}

	// 3. Update tx_hash & status confirmed
	_, err = h.DB.Exec(`
		UPDATE files SET blockchain_tx_hash = ?, blockchain_status = ? WHERE id = ?
	`, txHash, "confirmed", fileID)
	if err != nil {
		return models.File{}, "", http.StatusInternalServerError, fmt.Errorf("failed to update blockchain tx hash")
	}

	return models.File{
		ID:               fileID,
		OriginalName:     originalName,
		StoredName:       storedName,
		MimeType:         mimeType,
		Size:             size,
		SHA256:           sha256Hash,
		CreatedAt:        createdAt,
		BlockchainTxHash: txHash,
		BlockchainStatus: "confirmed",
	}, fileID, http.StatusCreated, nil
}

func (h *FileHandler) DeleteFileByID(id string) (int, error) {
	var storedName string
	err := h.DB.QueryRow(`SELECT stored_name FROM files WHERE id = ?`, id).Scan(&storedName)
	if err == sql.ErrNoRows {
		return http.StatusNotFound, fmt.Errorf("file not found")
	}
	if err != nil {
		return http.StatusInternalServerError, fmt.Errorf("database error")
	}

	filePath := filepath.Join(h.StorageDir, storedName)
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		return http.StatusInternalServerError, fmt.Errorf("failed to delete stored file")
	}

	if _, err := h.DB.Exec(`DELETE FROM files WHERE id = ?`, id); err != nil {
		return http.StatusInternalServerError, fmt.Errorf("failed to delete metadata")
	}

	return http.StatusOK, nil
}

func (h *FileHandler) VerifyFileByID(id string) (VerifyResult, int, error) {
	var storedName, originalHash, txHash, txStatus string
	err := h.DB.QueryRow(`
		SELECT stored_name, sha256, blockchain_tx_hash, blockchain_status
		FROM files WHERE id = ?
	`, id).Scan(&storedName, &originalHash, &txHash, &txStatus)
	if err == sql.ErrNoRows {
		return VerifyResult{}, http.StatusNotFound, fmt.Errorf("file not found")
	}
	if err != nil {
		return VerifyResult{}, http.StatusInternalServerError, fmt.Errorf("database error")
	}

	filePath := filepath.Join(h.StorageDir, storedName)
	file, err := os.Open(filePath)
	if err != nil {
		return VerifyResult{}, http.StatusNotFound, fmt.Errorf("stored file not found")
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return VerifyResult{}, http.StatusInternalServerError, fmt.Errorf("failed to calculate file hash")
	}

	currentHash := strings.ToLower(hex.EncodeToString(hasher.Sum(nil)))
	originalHashNorm := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(originalHash), "0x"))
	cleanID := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(id), "0x"))

	if h.Blockchain == nil {
		return VerifyResult{}, http.StatusInternalServerError, fmt.Errorf("blockchain client not initialized")
	}

	var isValid bool
	var chainErr string
	validOnChain, err := h.Blockchain.VerifyFile(cleanID, currentHash)
	if err != nil {
		chainErr = err.Error()
	} else {
		isValid = validOnChain
	}

	dbMatch := currentHash == originalHashNorm

	status := "invalid_on_chain"
	message := "File hash does not match blockchain record"
	switch {
	case chainErr != "":
		status = "verification_error"
		message = "Blockchain verification error: " + chainErr
	case isValid && dbMatch:
		status = "valid"
		message = "File integrity verified on blockchain and database"
	case !isValid && !dbMatch:
		status = "tampered_local"
		message = "File content was modified compared to original record"
	case isValid && !dbMatch:
		status = "db_chain_mismatch"
		message = "Blockchain matches current file, but SQLite metadata differs"
	}

	httpStatus := http.StatusOK
	if status == "verification_error" {
		httpStatus = http.StatusBadGateway
	}

	return VerifyResult{
		Message:            message,
		FileID:             id,
		BlockchainTxHash:   txHash,
		BlockchainStatus:   txStatus,
		OriginalSHA256:     originalHashNorm,
		CurrentSHA256:      currentHash,
		DatabaseMatch:      dbMatch,
		BlockchainVerified: isValid,
		IntegrityStatus:    status,
		ChainError:         chainErr,
	}, httpStatus, nil
}
