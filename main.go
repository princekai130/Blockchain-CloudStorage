package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"blockvault/blockchain"
	"blockvault/database"
	"blockvault/handlers"
)

func main() {

	// 1. Membuat folder penyimpanan
	storageDir := "storage/uploads"

	if err := os.MkdirAll(storageDir, 0755); err != nil {
		log.Fatal("Failed to create storage directory:", err)
	}

	// 2. Menghubungkan database SQLite
	db, err := database.ConnectDB()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()

	// 3. Membuat tabel dan menjalankan migrasi
	if err := database.InitDB(db); err != nil {
		log.Fatal("Database initialization failed:", err)
	}

	// 4. Membaca konfigurasi Ethereum dari environment
	rpcURL := os.Getenv("SEPOLIA_RPC_URL")
	contractAddress := os.Getenv("CONTRACT_ADDRESS")
	privateKey := os.Getenv("SEPOLIA_PRIVATE_KEY")

	if rpcURL == "" || contractAddress == "" || privateKey == "" {
		log.Fatal("Ethereum configuration is incomplete")
	}

	// 5. Menghubungkan ke Ethereum Sepolia & inisialisasi kontrak
	bcClient, err := blockchain.NewClient(rpcURL, contractAddress)
	if err != nil {
		log.Fatal("Ethereum connection failed:", err)
	}
	defer bcClient.Close()

	// 6. Membuat file handler
	fileHandler := handlers.NewFileHandler(
		db,
		storageDir,
		bcClient,
		contractAddress,
		privateKey,
	)

	mux := http.NewServeMux()

	// Halaman Web (Frontend Go)
	pageHandler := handlers.NewPageHandler(fileHandler)
	mux.HandleFunc("/", pageHandler.Dashboard)
	mux.HandleFunc("/transactions", pageHandler.Transactions)
	mux.HandleFunc("/files/", pageHandler.FileRoute)
	mux.HandleFunc("/upload", pageHandler.Upload)

	// 7. Registrasi REST API
	mux.HandleFunc("/api/files", fileHandler.Files)
	mux.HandleFunc("/api/files/", fileHandler.FileByID)

	// 8. Health check
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"status":"ok","service":"BlockVault API"}`)
	})

	// 9. Menjalankan server
	fmt.Println("================================")
	fmt.Println("     BLOCKVAULT BACKEND")
	fmt.Println("================================")
	fmt.Println("Server running at http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
