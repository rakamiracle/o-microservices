package service

import "user-service/internal/model"

func FetchUsers() []model.User {
	return []model.User{
		{ID: 1, Name: "Azmi", Email: "azmi@mail.com"},
	}
}
