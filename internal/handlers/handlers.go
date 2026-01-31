package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
	"go-sprint6-project/internal/service"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusInternalServerError)
		return
	}
	if r.URL.Path != "/" {
		http.Error(w, "Not found", http.StatusInternalServerError)
		return
	}
	html, err := os.ReadFile("index.html")
	if err != nil {
		http.Error(w, fmt.Sprintf("Error reading HTML file: %v", err), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(html)
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusInternalServerError)
		return
	}
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error parsing form: %v", err), http.StatusInternalServerError)
		return
	}
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, fmt.Sprintf("Error getting file: %v", err), http.StatusInternalServerError)
		return
	}
	defer file.Close()
	content, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error reading file: %v", err), http.StatusInternalServerError)
		return
	}
	result, err := service.AutoDetectAndConvert(string(content))
	if err != nil {
		http.Error(w, fmt.Sprintf("Error converting content: %v", err), http.StatusInternalServerError)
		return
	}
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".txt"
	}
	timestamp := time.Now().UTC().Format("20060102150405")
	filename := fmt.Sprintf("result_%s%s", timestamp, ext)
	err = os.WriteFile(filename, []byte(result), 0644)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error saving result file: %v", err), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	response := fmt.Sprintf("Result:\n%s\n\nFile saved as: %s", result, filename)
	w.Write([]byte(response))
}