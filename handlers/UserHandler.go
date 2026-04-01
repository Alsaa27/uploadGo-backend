package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

func HandlerUser(w http.ResponseWriter, r *http.Request) {

	// Ambil JWT Token
	tokenString := r.Header.Get("Authorization")

	if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
		tokenString = tokenString[7:]
	} else {
		http.Error(w, "Invalid token format", http.StatusUnauthorized)
		return
	}

	// Validasi Token
	claim, err := ValidateToken(tokenString)
	if err != nil {
		http.Error(w, "Invalid token", http.StatusUnauthorized)
		return
	}

	// Koneksi Database
	dsn := "root:@tcp(127.0.0.1:3306)/backend?parseTime=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		http.Error(w, "Database connection error", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	// Variabel hasil query
	var fname, lname, email_addr string

	// Query + tangkap error
	err = db.QueryRow(
		`SELECT FNAME, LNAME, EMAIL_ADDR FROM users WHERE USERNAME = ?`,
		claim.UserID,
	).Scan(&fname, &lname, &email_addr)

	if err == sql.ErrNoRows {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Response struct
	profile := struct {
		Fname     string `json:"fname"`
		Lname     string `json:"lname"`
		Emailaddr string `json:"emailaddress"`
	}{
		Fname:     fname,
		Lname:     lname,
		Emailaddr: email_addr,
	}

	// Convert ke JSON
	jsonData, err := json.Marshal(profile)
	if err != nil {
		http.Error(w, "JSON error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}
