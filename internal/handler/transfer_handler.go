package handler

import (
	"bank_app/internal/models"
	"encoding/json"
	"net/http"

	"bank_app/internal/response"
	"bank_app/internal/service"
	"bank_app/internal/util"
	"bank_app/internal/validation"
)

type TransferHandler struct {
	transferService *service.TransferService
}

func NewTransferHandler(transferService *service.TransferService) *TransferHandler {
	return &TransferHandler{
		transferService: transferService,
	}
}

func (h *TransferHandler) Transfer(w http.ResponseWriter, r *http.Request) {
	var input models.TransferBetweenAccountInput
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

	err := h.transferService.Transfer(r.Context(), userID, input.FromAccountID, input.ToAccountID, int64(input.Amount*100), input.Description)
	if err != nil {
		response.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "перевод выполнен успешно"})

}

func (h *TransferHandler) Replenish(w http.ResponseWriter, r *http.Request) {
	var input models.TransferInput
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

	err := h.transferService.Replenish(r.Context(), input.AccountID, userID, int64(input.Amount*100), true)
	if err != nil {
		response.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "счет пополнен"})

}

func (h *TransferHandler) Withdraw(w http.ResponseWriter, r *http.Request) {
	var input models.TransferInput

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

	err := h.transferService.Replenish(r.Context(), input.AccountID, userID, int64(input.Amount*100), false)
	if err != nil {
		response.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.RespondWithJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "баланс уменьшен"})

}

func (h *TransferHandler) GetTransactionHistory(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(string)
	if !ok {
		response.WriteError(w, response.ErrUnauthorized)
		return
	}

	transactions, err := h.transferService.GetUserTransactions(r.Context(), userID)
	if err != nil {
		response.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var responseData []map[string]interface{}
	for _, tx := range transactions {
		responseData = append(responseData, map[string]interface{}{
			"id":              tx.ID,
			"from_account_id": tx.FromAccountID,
			"to_account_id":   tx.ToAccountID,
			"amount":          util.KopeksToRubles(tx.Amount),
			"type":            tx.Type,
			"status":          tx.Status,
			"description":     tx.Description,
			"created_at":      tx.CreatedAt,
		})
	}
	response.RespondWithJSON(w, http.StatusOK, responseData)

}
