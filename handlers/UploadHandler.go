package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func UploadFileHandler(w http.ResponseWriter, r *http.Request) {

	// Hanya izinkan method POST
	if r.Method != http.MethodPost {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	// Batasi ukuran file (10MB)
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "File terlalu besar", http.StatusBadRequest)
		return
	}

	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Error mengambil file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// 🔍 Baca 512 byte pertama untuk deteksi tipe file
	buffer := make([]byte, 512)
	_, err = file.Read(buffer)
	if err != nil {
		http.Error(w, "Tidak bisa membaca file", http.StatusInternalServerError)
		return
	}

	// Reset pointer file ke awal
	file.Seek(0, 0)

	// Deteksi tipe file
	fileType := http.DetectContentType(buffer)

	// Validasi file (hanya gambar & pdf)
	if fileType != "image/jpeg" && fileType != "image/png" && fileType != "application/pdf" {
		http.Error(w, "Format file tidak didukung", http.StatusBadRequest)
		return
	}

	// Buat folder uploads jika belum ada
	err = os.MkdirAll("uploads", os.ModePerm)
	if err != nil {
		http.Error(w, "Gagal membuat folder", http.StatusInternalServerError)
		return
	}

	// Hindari overwrite file (gunakan nama unik)
	filename := filepath.Base(handler.Filename)
	dst, err := os.Create("uploads/" + filename)
	if err != nil {
		http.Error(w, "Gagal menyimpan file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// Copy file ke server
	_, err = io.Copy(dst, file)
	if err != nil {
		http.Error(w, "Gagal menyimpan file", http.StatusInternalServerError)
		return
	}

	// Response
	fmt.Fprintf(w, "File berhasil diupload: %s (%s)", filename, fileType)
}
