package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

// Struktur untuk output JSON
type UserProfile struct {
	Username string `json:"username"`
	Fname    string `json:"fname"`
	Lname    string `json:"lname"`
	Email    string `json:"email"`
	Dob      string `json:"dob"`
}

func UserHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Ambil dan Validasi Token
	tokenString := r.Header.Get("Authorization")
	if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
		tokenString = tokenString[7:]
	} else {
		http.Error(w, "Invalid token format", http.StatusUnauthorized)
		return
	}

	claim, err := ValidateToken(tokenString)
	if err != nil {
		http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
		return
	}

	// 2. CEK ROLE (Hanya 'Admin' yang boleh akses)
	if claim.Role != "Admin" {
		res := map[string]interface{}{
			"Code":    401,
			"Message": "Unauthorized Message", // Pesan sesuai instruksi soal
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(res)
		return
	}

	// 3. JIKA ADMIN, AMBIL DATA DARI TABEL 'users'
	dsn := "root:@tcp(127.0.0.1:3306)/backend?parseTime=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	// Query ke tabel users
	rows, err := db.Query(`SELECT USERNAME, FNAME, LNAME, EMAIL_ADDR, DOB FROM users`)
	if err != nil {
		http.Error(w, "Query error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []UserProfile
	for rows.Next() {
		var u UserProfile

		// Gunakan sql.NullString untuk kolom yang bisa bernilai NULL di database
		var email, dob sql.NullString

		// Scan data dari setiap baris
		err := rows.Scan(&u.Username, &u.Fname, &u.Lname, &email, &dob)
		if err != nil {
			fmt.Println("Scan error:", err)
			continue
		}

		// Jika nilainya valid (tidak NULL), masukkan ke struct
		if email.Valid {
			u.Email = email.String
		}
		if dob.Valid {
			u.Dob = dob.String
		}

		users = append(users, u)
	}

	// 4. KEMBALIKAN DAFTAR USER SEBAGAI JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
