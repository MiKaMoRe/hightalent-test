package service

import (
	"github.com/MiKaMoRe/hightalent-test/internal/models"
	"github.com/MiKaMoRe/hightalent-test/internal/repository"
)

type QuestionService interface {
	GetAll() ([]*models.Question, error)
	Get(id uint) (*models.Question, error)
	CreateQuestion(question *models.Question) error
	DeleteQuestion(id uint) error
}

type questionService struct {
	questionRepo repository.QuestionRepository
}

func NewQuestionService(questionRepo repository.QuestionRepository) QuestionService {
	return &questionService{questionRepo}
}

func (s *questionService) GetAll() ([]*models.Question, error) {
	return s.questionRepo.GetAll()
}

func (s *questionService) Get(id uint) (*models.Question, error) {
	return s.questionRepo.Get(id)
}

func (s *questionService) CreateQuestion(question *models.Question) error {
	return s.questionRepo.Create(question)
}

func (s *questionService) DeleteQuestion(id uint) error {
	return s.questionRepo.Delete(id)
}
