package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	//Jangan lupa lakukan "go mod init nama_project_anda"
	//Jangan lupa lakukan "go get github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-jwt/jwt/v5"
)

type Products struct {
	Product_ID int
	Product    string
	Owner      string
}

// @Summary Get customers list
// @Description Get customers list
// @Tags customers
// @Accept  json
// @Produce  json
// @Success 200 {object} map[string]string
// @Security BearerAuth
// @Router / [get]
func HandlerData(w http.ResponseWriter, r *http.Request) {

	//Define Data Source Name
	//Username: root
	//Password: passcode (Jika tidak ada, bisa dikosongkan)
	//Database IP: 127.0.0.1
	//Database Port: 3306
	//Database Name: latihan

	tokenString := r.Header.Get("Authorization")
	if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
		tokenString = tokenString[7:]
	} else {
		http.Error(w, "Invalid token format", http.StatusUnauthorized)
		return
	}
	claim, err := ValidateToken(tokenString)
	_ = claim
	if err != nil {
		http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
		return
	}
	dsn := "root:@tcp(127.0.0.1:3306)/backend?parseTime=true"

	//Connect to Database
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println(err)
		return
	}

	//Check Connection
	err = db.Ping()
	if err != nil {
		fmt.Println(err)
		return
	}

	res, err := db.Query(`SELECT PRODUCT_ID, PRODUCT, OWNER FROM products`)
	if err != nil {
		fmt.Println(err)
		return
	}

	var customers []Products
	for res.Next() {
		var customer Products
		res.Scan(&customer.Product_ID, &customer.Product, &customer.Owner)
		customers = append(customers, customer)
	}

	jsonData, err := json.Marshal(customers)
	if err != nil {
		fmt.Println(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)

	// fmt.Fprintf(w, "Connection Success")

	// err := godotenv.Load()
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }
	// apiKey := r.Header.Get("X-API-Key")

	// if apiKey != os.Getenv("API_KEY") {
	// 	http.Error(w, "Unauthorized: Invalid API key", http.StatusUnauthorized)
	// 	return
	// }

}

type Claims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"` // Tambahkan baris ini
	jwt.RegisteredClaims
}

func ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		// Validate the expected signing method is HMAC (for HS256)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		// return handlers.JwtKey, nil
		var JwtKey = []byte("ini-juga-coba")
		return JwtKey, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}
