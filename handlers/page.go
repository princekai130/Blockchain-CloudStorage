package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"blockvault/models"
	"blockvault/web"
)

type PageHandler struct {
	Files *FileHandler
}

type DetailPageData struct {
	File         models.File
	Verification *VerifyResult
}

func NewPageHandler(files *FileHandler) *PageHandler {
	return &PageHandler{Files: files}
}

func (p *PageHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	p.renderDashboard(w, "", "")
}

func (p *PageHandler) renderDashboard(w http.ResponseWriter, notice, errMsg string) {
	files, err := p.loadFiles()
	if err != nil {
		http.Error(w, "Failed to load files", http.StatusInternalServerError)
		return
	}

	confirmed, issues := 0, 0
	for _, f := range files {
		if f.BlockchainStatus == "confirmed" {
			confirmed++
		} else {
			issues++
		}
	}

	data := struct {
		TotalFiles     int
		ConfirmedCount int
		IssueCount     int
		Files          []models.File
	}{
		TotalFiles:     len(files),
		ConfirmedCount: confirmed,
		IssueCount:     issues,
		Files:          files,
	}

	_ = web.Render(w, "dashboard.html", web.PageData{
		Title:       "Dashboard",
		ActivePage:  "dashboard",
		FlashNotice: notice,
		FlashError:  errMsg,
		Data:        data,
	})
}

func (p *PageHandler) Upload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadSize+(1<<20))
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		p.renderDashboard(w, "", "Upload gagal: format tidak valid atau ukuran melebihi batas.")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		p.renderDashboard(w, "", "Upload gagal: file wajib dipilih.")
		return
	}
	defer file.Close()

	res, _, _, err := p.Files.SaveAndRegisterFile(
		file,
		header.Filename,
		header.Header.Get("Content-Type"),
		header.Size,
	)
	if err != nil {
		p.renderDashboard(w, "", "Upload gagal: "+err.Error())
		return
	}

	p.renderDashboard(w, "File "+res.OriginalName+" berhasil di-upload & tercatat di Sepolia.", "")
}

func (p *PageHandler) Transactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	files, err := p.loadFiles()
	if err != nil {
		http.Error(w, "Failed to load transactions", http.StatusInternalServerError)
		return
	}

	_ = web.Render(w, "transactions.html", web.PageData{
		Title:      "Riwayat Transaksi",
		ActivePage: "transactions",
		Data:       files,
	})
}

func (p *PageHandler) FileRoute(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/files/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		http.NotFound(w, r)
		return
	}

	id := parts[0]

	// GET /files/{id}
	if len(parts) == 1 && r.Method == http.MethodGet {
		file, err := p.loadFileByID(id)
		if err == sql.ErrNoRows {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		_ = web.Render(w, "detail.html", web.PageData{
			Title:      "Detail File",
			ActivePage: "dashboard",
			Data:       DetailPageData{File: file},
		})
		return
	}

	// POST /files/{id}/verify
	if len(parts) == 2 && parts[1] == "verify" && r.Method == http.MethodPost {
		file, err := p.loadFileByID(id)
		if err == sql.ErrNoRows {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		vRes, _, vErr := p.Files.VerifyFileByID(id)
		notice, flashErr := "", ""
		var vPtr *VerifyResult
		if vErr != nil {
			flashErr = "Verifikasi gagal: " + vErr.Error()
		} else {
			vPtr = &vRes
			if vRes.IntegrityStatus == "valid" {
				notice = "Integritas file valid di SQLite dan Sepolia."
			} else {
				flashErr = "Status integritas: " + vRes.IntegrityStatus + " — " + vRes.Message
			}
		}

		_ = web.Render(w, "detail.html", web.PageData{
			Title:       "Detail File",
			ActivePage:  "dashboard",
			FlashNotice: notice,
			FlashError:  flashErr,
			Data: DetailPageData{
				File:         file,
				Verification: vPtr,
			},
		})
		return
	}

	// POST /files/{id}/delete
	if len(parts) == 2 && parts[1] == "delete" && r.Method == http.MethodPost {
		_, delErr := p.Files.DeleteFileByID(id)
		if delErr != nil {
			p.renderDashboard(w, "", "Hapus gagal: "+delErr.Error())
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	http.NotFound(w, r)
}

func (p *PageHandler) loadFiles() ([]models.File, error) {
	rows, err := p.Files.DB.Query(`
		SELECT id, original_name, stored_name, mime_type, size, sha256,
		       created_at, blockchain_tx_hash, blockchain_status
		FROM files
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []models.File
	for rows.Next() {
		var f models.File
		if err := rows.Scan(
			&f.ID, &f.OriginalName, &f.StoredName, &f.MimeType,
			&f.Size, &f.SHA256, &f.CreatedAt, &f.BlockchainTxHash, &f.BlockchainStatus,
		); err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, rows.Err()
}

func (p *PageHandler) loadFileByID(id string) (models.File, error) {
	var f models.File
	err := p.Files.DB.QueryRow(`
		SELECT id, original_name, stored_name, mime_type, size, sha256,
		       created_at, blockchain_tx_hash, blockchain_status
		FROM files WHERE id = ?
	`, id).Scan(
		&f.ID, &f.OriginalName, &f.StoredName, &f.MimeType,
		&f.Size, &f.SHA256, &f.CreatedAt, &f.BlockchainTxHash, &f.BlockchainStatus,
	)
	return f, err
}
