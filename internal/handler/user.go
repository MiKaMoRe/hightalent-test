package handler

import (
	"encoding/json"
	"net/http"

	"github.com/MiKaMoRe/hightalent-test/internal/models"
	"github.com/MiKaMoRe/hightalent-test/internal/service"
	"github.com/MiKaMoRe/hightalent-test/pkg/response"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService}
}

type CreateUserRequest struct {
	Name string `json:"name" binding:"required,name"`
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if req.Name == "" {
		response.BadRequest(w, "Invalid text")
		return
	}

	user := &models.User{
		Name: req.Name,
	}

	if err := h.userService.CreateUser(user); err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	response.Created(w, "User created successfully", user)
}
