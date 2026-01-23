package main

import (
	"log"
	"net/http"

	"user-service/config"
	"user-service/internal/handler"
	"user-service/internal/repository"
	"user-service/internal/service"
)

func main() {
	db, err := config.ConnectDB()
	if err != nil {
		log.Fatal(err)
	}

	repo := &repository.UserRepository{DB: db}
	svc := &service.UserService{Repo: repo}
	h := &handler.UserHandler{Service: svc}

	mux := http.NewServeMux()
	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.GetUsers(w, r)
		} else if r.Method == http.MethodPost {
			h.CreateUser(w, r)
		}
	})

	log.Println("User Service running on :8001")
	log.Fatal(http.ListenAndServe(":8001", mux))
}
