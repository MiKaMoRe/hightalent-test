package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/MiKaMoRe/hightalent-test/internal/logger"
	"github.com/MiKaMoRe/hightalent-test/internal/models"
	"github.com/MiKaMoRe/hightalent-test/internal/repository"
	"github.com/MiKaMoRe/hightalent-test/internal/service"
	"github.com/MiKaMoRe/hightalent-test/pkg/response"
)

type AnswerHandler struct {
	answerService service.AnswerService
}

type CreateAnswerRequest struct {
	Text   string `json:"text" binding:"required,text"`
	UserID uint   `json:"user_id" binding:"required,user_id"`
}

func NewAnswerHandler(answerService service.AnswerService) *AnswerHandler {
	return &AnswerHandler{
		answerService: answerService,
	}
}

func (h *AnswerHandler) Get(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := pathValuesUint(idStr)
	if err != nil {
		logger.Error("Error while parsing answer id")
		response.BadRequest(w, "ID is invalid")
		return
	}

	answer, err := h.answerService.Get(uint(id))
	if err == repository.ErrNotFound {
		response.NotFound(w, err.Error())
		return
	}

	if err != nil {
		response.InternalServerError(w, err.Error())
		return
	}

	response.OK(w, answer)
}

func (h *AnswerHandler) DeleteAnswer(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := pathValuesUint(idStr)
	if err != nil {
		logger.Error("Error while parsing answer id")
		response.BadRequest(w, "ID is invalid")
		return
	}

	err = h.answerService.DeleteAnswer(uint(id))
	if err == repository.ErrNotFound {
		response.NotFound(w, err.Error())
		return
	}

	response.OK(w, err)
}

func (h *AnswerHandler) CreateAnswer(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := pathValuesUint(idStr)
	if err != nil {
		logger.Error("Error while parsing answer id")
		response.BadRequest(w, "ID is invalid")
		return
	}

	var req CreateAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	fmt.Println(req.UserID, id)

	answer := &models.Answer{
		Text:       req.Text,
		UserID:     req.UserID,
		QuestionID: id,
	}

	fmt.Println(answer)
	if err := h.answerService.CreateAnswer(answer); err != nil {
		response.InternalServerError(w, "Error while creating user")
		return
	}

	response.Created(w, "Answer created successfully", answer)
}
