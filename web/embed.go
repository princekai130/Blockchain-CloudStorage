package web

import (
	"embed"
	"fmt"
	"html/template"
	"net/http"
)

//go:embed templates/*.html
var templateFS embed.FS

type PageData struct {
	Title       string
	ActivePage  string
	FlashNotice string
	FlashError  string
	Data        any
}

var funcMap = template.FuncMap{
	"etherscanTx": func(txHash string) string {
		if txHash == "" {
			return ""
		}
		return "https://sepolia.etherscan.io/tx/" + txHash
	},
	"shortHash": func(h string) string {
		if len(h) <= 14 {
			return h
		}
		return h[:8] + "..." + h[len(h)-6:]
	},
	"formatBytes": func(b int64) string {
		const unit = 1024
		if b < unit {
			return fmt.Sprintf("%d B", b)
		}
		div, exp := int64(unit), 0
		for n := b / unit; n >= unit; n /= unit {
			div *= unit
			exp++
		}
		return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
	},
}

func Render(w http.ResponseWriter, name string, data PageData) error {
	tmpl, err := template.New("base").Funcs(funcMap).ParseFS(
		templateFS,
		"templates/layout.html",
		"templates/"+name,
	)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	return tmpl.ExecuteTemplate(w, "layout", data)
}
