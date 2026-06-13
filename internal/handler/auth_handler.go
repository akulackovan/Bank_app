package handler

import (
	"encoding/json"
	"net/http"

	"bank_app/internal/models"
	"bank_app/internal/response"
	"bank_app/internal/service"
	"bank_app/internal/validation"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(s *service.UserService) *UserHandler {
	return &UserHandler{userService: s}
}

type TokenResponse struct {
	Token string       `json:"token"`
	Type  string       `json:"token_type"`
	User  *models.User `json:"user"`
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input models.RegisterInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, response.ErrInvalidInput)
		return
	}

	if errors := validation.ValidateStruct(input); len(errors) > 0 {
		response.RespondWithValidationError(w, errors)
		return
	}

	user, err := h.userService.Register(r.Context(),
		input.Username,
		input.Password,
		input.Email,
	)
	if err != nil {
		response.RespondWithError(w, http.StatusConflict, err.Error())
		return
	}

	response.RespondWithJSON(w, http.StatusCreated, user)

}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input models.LoginInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, response.ErrInvalidInput)
		return
	}

	user, token, status, err := h.userService.Login(r.Context(), input.Username, input.Password)

	if err != nil {
		response.RespondWithError(w, status, err.Error())
		return
	}

	response.RespondWithJSON(w, http.StatusOK, TokenResponse{
		Token: token,
		Type:  "Bearer",
		User:  user,
	})

}

func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(string)
	if !ok {
		response.WriteError(w, response.ErrUnauthorized)
		return
	}

	user, err := h.userService.GetUserByID(r.Context(), userID)
	if err != nil {
		response.RespondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	response.RespondWithJSON(w, http.StatusOK, user)
}
