package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func ChangePasswordHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Validasi Token dari Header Authorization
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

	// 2. Baca Body Request (Old Password, New Password)
	var req ChangePasswordRequest
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// 3. Koneksi ke Database (Gunakan DSN yang sama dengan login)
	dsn := "root:@tcp(127.0.0.1:3306)/backend?parseTime=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	// 4. Cek apakah Old Password cocok dengan yang ada di database
	var currentPassword string
	// Asumsi nama tabel adalah login_account dan kolomnya USER, PASS seperti di LoginHandler
	err = db.QueryRow(`SELECT PASS FROM login_account WHERE USER = ?`, claim.UserID).Scan(&currentPassword)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "User not found", http.StatusNotFound)
		} else {
			http.Error(w, "Database error", http.StatusInternalServerError)
		}
		return
	}

	if currentPassword != req.OldPassword {
		res := map[string]interface{}{
			"Code":    401,
			"Message": "Old password does not match",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(res)
		return
	}

	// 5. Update ke New Password
	_, err = db.Exec(`UPDATE login_account SET PASS = ? WHERE USER = ?`, req.NewPassword, claim.UserID)
	if err != nil {
		http.Error(w, "Failed to update password", http.StatusInternalServerError)
		return
	}

	// 6. Return JSON Response Message (Code, Message) sesuai soal
	res := map[string]interface{}{
		"Code":    200,
		"Message": "Password changed successfully",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}
