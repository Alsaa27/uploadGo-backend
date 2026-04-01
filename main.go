package main

import (
	"fmt"
	"log"
	"net/http"

	"loginsystem/routes"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Env tidak ditemukan:", err)
	}

	routes.RegisterRoutes()
	http.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))
	fmt.Println("Server running di :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
