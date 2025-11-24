package repository

import (
	"github.com/MiKaMoRe/hightalent-test/internal/database"
	"github.com/MiKaMoRe/hightalent-test/internal/logger"
	"github.com/MiKaMoRe/hightalent-test/internal/models"
)

type AnswerRepository interface {
	Create(answer *models.Answer) error
	Get(id uint) (*models.Answer, error)
	Delete(id uint) error
}

type answerRepository struct {
	db *database.Database
}

func NewAnswerRepository(db *database.Database) AnswerRepository {
	return &answerRepository{db: db}
}

func (r *answerRepository) Create(answer *models.Answer) error {
	return r.db.Create(answer).Error
}

func (r *answerRepository) Get(id uint) (*models.Answer, error) {
	var answer models.Answer
	result := r.db.First(&answer, id)

	if result.RowsAffected == 0 {
		logger.Debug(ErrNotFound.Error())
		return nil, ErrNotFound
	}

	if result.Error != nil {
		logger.Debug(result.Error.Error())
		return nil, result.Error
	}

	return &answer, nil
}

func (r *answerRepository) Delete(id uint) error {
	var answer models.Answer
	result := r.db.Delete(&answer, id)

	if result.RowsAffected == 0 {
		logger.Debug(ErrNotFound.Error())
		return ErrNotFound
	}

	return result.Error
}
