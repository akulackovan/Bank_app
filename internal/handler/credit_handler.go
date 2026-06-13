package handler

import (
	"bank_app/internal/models"
	"encoding/json"
	"net/http"

	"bank_app/internal/response"
	"bank_app/internal/service"
	"bank_app/internal/validation"

	"github.com/gorilla/mux"
)

type CreditHandler struct {
	creditService *service.CreditService
}

func NewCreditHandler(creditService *service.CreditService) *CreditHandler {
	return &CreditHandler{creditService: creditService}
}

func (h *CreditHandler) IssueCredit(w http.ResponseWriter, r *http.Request) {

	var input models.IssueCreditInput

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

	err := h.creditService.IssueCredit(r.Context(), userID, input.AccountID, int64(input.Amount*100), input.TermMonths)
	if err != nil {
		response.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "кредит выдан успешно"})

}

func (h *CreditHandler) GetCredits(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(string)
	if !ok {
		response.WriteError(w, response.ErrUnauthorized)
		return
	}

	credits, err := h.creditService.GetCredits(r.Context(), userID)
	if err != nil {
		response.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.RespondWithJSON(w, http.StatusOK, credits)
}

func (h *CreditHandler) GetSchedule(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(string)
	if !ok {
		response.WriteError(w, response.ErrUnauthorized)
		return
	}

	vars := mux.Vars(r)
	creditID := vars["creditId"]

	schedule, err := h.creditService.GetSchedule(r.Context(), creditID, userID)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	response.RespondWithJSON(w, http.StatusOK, schedule)
}

func (h *CreditHandler) PayCredit(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(string)
	if !ok {
		response.WriteError(w, response.ErrUnauthorized)
		return
	}

	vars := mux.Vars(r)
	creditID := vars["creditId"]

	err := h.creditService.PayCredit(r.Context(), creditID, userID)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	response.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "оплачено"})
}
