package main

import (
	"log"
	"net/http"

	"user-service/internal/handler"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/users", handler.GetUsers)

	log.Println("User Service running on :8001")
	log.Fatal(http.ListenAndServe(":8001", mux))
}
