package service

import (
	"github.com/MiKaMoRe/hightalent-test/internal/models"
	"github.com/MiKaMoRe/hightalent-test/internal/repository"
)

type AnswerService interface {
	Get(id uint) (*models.Answer, error)
	CreateAnswer(answer *models.Answer) error
	DeleteAnswer(id uint) error
}

type answerService struct {
	answerRepo repository.AnswerRepository
}

func NewAnswerService(answerRepo repository.AnswerRepository) AnswerService {
	return &answerService{answerRepo}
}

func (s *answerService) Get(id uint) (*models.Answer, error) {
	return s.answerRepo.Get(id)
}

func (s *answerService) CreateAnswer(answer *models.Answer) error {
	return s.answerRepo.Create(answer)
}

func (s *answerService) DeleteAnswer(id uint) error {
	return s.answerRepo.Delete(id)
}
