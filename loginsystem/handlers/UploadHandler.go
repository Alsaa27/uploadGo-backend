package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func UploadFileHandler(w http.ResponseWriter, r *http.Request) {
	// Batasi ukuran file (10MB)
	r.ParseMultipartForm(10 << 20)

	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Error mengambil file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Buat folder uploads jika belum ada
	os.MkdirAll("uploads", os.ModePerm)

	// Buat file tujuan
	dst, err := os.Create("uploads/" + handler.Filename)
	if err != nil {
		http.Error(w, "Gagal menyimpan file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// Copy file
	_, err = io.Copy(dst, file)
	if err != nil {
		http.Error(w, "Gagal copy file", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "File berhasil diupload: %s", handler.Filename)
}
