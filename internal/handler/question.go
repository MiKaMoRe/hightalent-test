package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/MiKaMoRe/hightalent-test/internal/logger"
	"github.com/MiKaMoRe/hightalent-test/internal/models"
	"github.com/MiKaMoRe/hightalent-test/internal/repository"
	"github.com/MiKaMoRe/hightalent-test/internal/service"
	"github.com/MiKaMoRe/hightalent-test/pkg/response"
)

type QuestionHandler struct {
	questionService service.QuestionService
}

type CreateQuestionRequest struct {
	Text string `json:"text" binding:"required,text"`
}

func NewQuestionHandler(questionService service.QuestionService) *QuestionHandler {
	return &QuestionHandler{
		questionService: questionService,
	}
}

func (h *QuestionHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	questions, err := h.questionService.GetAll()
	if err != nil {
		response.InternalServerError(w, err.Error())
		return
	}

	response.OK(w, questions)
}

func (h *QuestionHandler) Get(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	if idStr == "" {
		logger.Error("Error while getting question: id unreadable")
		response.BadRequest(w, "ID unreadable")
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		logger.Error("Error while parsint question id")
		response.BadRequest(w, "ID is invalid")
		return
	}

	question, err := h.questionService.Get(uint(id))
	if err == repository.ErrNotFound {
		response.NotFound(w, err.Error())
		return
	}

	if err != nil {
		response.InternalServerError(w, err.Error())
		return
	}

	response.OK(w, question)
}

func (h *QuestionHandler) DeleteQuestion(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	if idStr == "" {
		logger.Error("Error while getting question: id unreadable")
		response.BadRequest(w, "ID unreadable")
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		logger.Error("Error while parsint question id", "error", err)
		response.BadRequest(w, "ID is invalid")
		return
	}

	err = h.questionService.DeleteQuestion(uint(id))
	if err == repository.ErrNotFound {
		response.NotFound(w, err.Error())
		return
	}

	response.OK(w, err)
}

func (h *QuestionHandler) CreateQuestion(w http.ResponseWriter, r *http.Request) {
	var req CreateQuestionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if req.Text == "" {
		response.BadRequest(w, "Invalid text")
		return
	}

	question := &models.Question{
		Text: &req.Text,
	}

	if err := h.questionService.CreateQuestion(question); err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	response.Created(w, "Question created successfully", question)
}
