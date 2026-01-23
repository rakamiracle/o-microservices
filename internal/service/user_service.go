package service

import (
	"user-service/internal/model"
	"user-service/internal/repository"
)

type UserService struct {
	Repo *repository.UserRepository
}

func (s *UserService) GetUsers() ([]model.User, error) {
	return s.Repo.GetAll()
}

func (s *UserService) CreateUser(user model.User) error {
	return s.Repo.Create(user)
}