package handler

import (
	"encoding/json"
	"net/http"

	"user-service/internal/service"
)

func GetUsers(w http.ResponseWriter, r *http.Request) {
	users := service.FetchUsers()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
