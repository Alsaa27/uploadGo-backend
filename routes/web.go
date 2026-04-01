package routes

import (
	"loginsystem/handlers"
	"net/http"
)

func RegisterRoutes() {
	http.HandleFunc("/login", handlers.Login_Attempt)
	http.HandleFunc("/upload", handlers.UploadFileHandler)
	http.HandleFunc("/change_password", handlers.ChangePasswordHandler)
	http.HandleFunc("/products", handlers.HandlerData)
	http.HandleFunc("/users_list", handlers.UserHandler)
	http.HandleFunc("/", handlers.UploadPageHandler)
}
