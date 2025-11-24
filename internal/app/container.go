package app

import (
	"github.com/MiKaMoRe/hightalent-test/internal/database"
	"github.com/MiKaMoRe/hightalent-test/internal/handler"
	"github.com/MiKaMoRe/hightalent-test/internal/repository"
	"github.com/MiKaMoRe/hightalent-test/internal/service"
)

type Container struct {
	QuestionRepo repository.QuestionRepository
	AnswerRepo   repository.AnswerRepository
	UserRepo     repository.UserRepository

	QuestionService service.QuestionService
	AnswerService   service.AnswerService
	UserService     service.UserService

	QuestionHandler *handler.QuestionHandler
	AnswerHandler   *handler.AnswerHandler
	UserHandler     *handler.UserHandler
}

func NewContainer(db *database.Database) *Container {
	c := &Container{}

	c.QuestionRepo = repository.NewQuestionRepository(db)
	c.AnswerRepo = repository.NewAnswerRepository(db)
	c.UserRepo = repository.NewUserRepository(db)

	c.QuestionService = service.NewQuestionService(c.QuestionRepo)
	c.AnswerService = service.NewAnswerService(c.AnswerRepo)
	c.UserService = service.NewUserService(c.UserRepo)

	c.QuestionHandler = handler.NewQuestionHandler(c.QuestionService)
	c.AnswerHandler = handler.NewAnswerHandler(c.AnswerService)
	c.UserHandler = handler.NewUserHandler(c.UserService)

	return c
}
