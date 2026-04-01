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
		fmt.Println(err)
	}

	routes.RegisterRoutes()

	fmt.Println("Server running di :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
