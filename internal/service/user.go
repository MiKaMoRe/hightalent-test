package service

import (
	"github.com/MiKaMoRe/hightalent-test/internal/models"
	"github.com/MiKaMoRe/hightalent-test/internal/repository"
)

type UserService interface {
	CreateUser(user *models.User) error
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

func (s *userService) CreateUser(user *models.User) error {
	return s.userRepo.Create(user)
}
