package repository

import (
	"github.com/MiKaMoRe/hightalent-test/internal/database"
	"github.com/MiKaMoRe/hightalent-test/internal/models"
)

type UserRepository interface {
	Create(user *models.User) error
}

type userRepository struct {
	db *database.Database
}

func NewUserRepository(db *database.Database) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}
