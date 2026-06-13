package handler

import (
	"bank_app/internal/validation"
	"encoding/json"
	"net/http"

	"bank_app/internal/response"
	"bank_app/internal/service"
)

type CardHandler struct {
	cardService *service.CardService
}

func NewCardHandler(cardService *service.CardService) *CardHandler {
	return &CardHandler{cardService: cardService}
}

func (h *CardHandler) GetCards(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(string)
	if !ok {
		response.WriteError(w, response.ErrUnauthorized)
		return
	}

	cards, err := h.cardService.GetUserCards(r.Context(), userID)
	if err != nil {
		response.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var responseData []map[string]interface{}
	for _, card := range cards {
		responseData = append(responseData, map[string]interface{}{
			"id":         card.ID,
			"account_id": card.AccountID,
			"number":     "****" + card.LastFour,
			"expiry":     card.Expiry.Format("01/06"),
			"created_at": card.CreatedAt,
		})
	}

	response.RespondWithJSON(w, http.StatusOK, responseData)

}

func (h *CardHandler) CreateCard(w http.ResponseWriter, r *http.Request) {
	var input struct {
		AccountID string `json:"account_id" validate:"required,uuid"`
	}

	userID, ok := r.Context().Value("user_id").(string)
	if !ok {
		response.WriteError(w, response.ErrUnauthorized)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, response.ErrInvalidInput)
		return
	}
	if errors := validation.ValidateStruct(input); len(errors) > 0 {
		response.RespondWithValidationError(w, errors)
		return
	}

	card, number, cvv, err := h.cardService.GenerateCard(r.Context(), userID, input.AccountID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	response.RespondWithJSON(w, http.StatusCreated, map[string]interface{}{
		"id":         card.ID,
		"account_id": card.AccountID,
		"number":     number,
		"cvv":        cvv,
		"expiry":     card.Expiry.Format("01/06"),
		"created_at": card.CreatedAt,
	})

}
