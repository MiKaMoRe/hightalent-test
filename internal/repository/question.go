package repository

import (
	"github.com/MiKaMoRe/hightalent-test/internal/database"
	"github.com/MiKaMoRe/hightalent-test/internal/logger"
	"github.com/MiKaMoRe/hightalent-test/internal/models"
)

type QuestionRepository interface {
	Create(question *models.Question) error
	GetAll() ([]*models.Question, error)
	Get(id uint) (*models.Question, error)
	Delete(id uint) error
}

type questionRepository struct {
	db *database.Database
}

func NewQuestionRepository(db *database.Database) QuestionRepository {
	return &questionRepository{db: db}
}

func (r *questionRepository) Create(question *models.Question) error {
	return r.db.Create(question).Error
}

func (r *questionRepository) GetAll() ([]*models.Question, error) {
	questions := []*models.Question{}
	result := r.db.Find(&questions)

	if result.RowsAffected == 0 {
		logger.Debug(ErrNotFound.Error())
		return nil, ErrNotFound
	}

	if result.Error != nil {
		logger.Debug(result.Error.Error())
		return nil, result.Error
	}

	return questions, nil
}

func (r *questionRepository) Get(id uint) (*models.Question, error) {
	var question models.Question
	result := r.db.First(&question, id)

	if result.RowsAffected == 0 {
		logger.Debug(ErrNotFound.Error())
		return nil, ErrNotFound
	}

	if result.Error != nil {
		logger.Debug(result.Error.Error())
		return nil, result.Error
	}

	return &question, nil
}

func (r *questionRepository) Delete(id uint) error {
	var question models.Question
	result := r.db.Delete(&question, id)

	if result.RowsAffected == 0 {
		logger.Debug(ErrNotFound.Error())
		return ErrNotFound
	}

	return result.Error
}
