package database

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

func ConnectDB() (*sql.DB, error) {

	// Membuat folder database jika belum tersedia
	if err := os.MkdirAll("database", 0755); err != nil {
		return nil, err
	}

	// Membuka database SQLite
	db, err := sql.Open("sqlite", "database/blockvault.db")
	if err != nil {
		return nil, err
	}

	// Membatasi koneksi untuk SQLite
	db.SetMaxOpenConns(1)

	// Memeriksa koneksi database
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	fmt.Println("SQLite database connected!")

	return db, nil
}

func InitDB(db *sql.DB) error {

	query := `
	CREATE TABLE IF NOT EXISTS files (
		id TEXT PRIMARY KEY,
		original_name TEXT NOT NULL,
		stored_name TEXT NOT NULL,
		mime_type TEXT NOT NULL,
		size INTEGER NOT NULL,
		sha256 TEXT NOT NULL,
		created_at TEXT NOT NULL,
		blockchain_tx_hash TEXT NOT NULL DEFAULT '',
		blockchain_status TEXT NOT NULL DEFAULT 'pending'
	);
	`
	for _, column := range []struct {
		name       string
		definition string
	}{
		{"blockchain_tx_hash", "TEXT NOT NULL DEFAULT ''"},
		{"blockchain_status", "TEXT NOT NULL DEFAULT 'pending'"},
	} {

		rows, err := db.Query("PRAGMA table_info(files)")
		if err != nil {
			return err
		}

		exists := false

		for rows.Next() {
			var cid, notNull, pk int
			var name, dataType string
			var defaultValue sql.NullString

			if err := rows.Scan(
				&cid,
				&name,
				&dataType,
				&notNull,
				&defaultValue,
				&pk,
			); err != nil {
				rows.Close()
				return err
			}

			if name == column.name {
				exists = true
			}
		}

		err = rows.Err()
		rows.Close()

		if err != nil {
			return err
		}

		if !exists {
			query := "ALTER TABLE files ADD COLUMN " +
				column.name + " " + column.definition

			if _, err := db.Exec(query); err != nil {
				return err
			}
		}
	}

	_, err := db.Exec(query)

	if err != nil {
		return err
	}

	fmt.Println("Files table initialized!")

	return nil
}
