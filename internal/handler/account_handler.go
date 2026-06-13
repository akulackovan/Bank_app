package handler

import (
	"net/http"

	"bank_app/internal/response"
	"bank_app/internal/service"
	"bank_app/internal/util"
)

type AccountHandler struct {
	accountService *service.AccountService
}

func NewAccountHandler(accountService *service.AccountService) *AccountHandler {
	return &AccountHandler{accountService: accountService}
}

func (h *AccountHandler) GetAccounts(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(string)
	if !ok {
		response.WriteError(w, response.ErrUnauthorized)
		return
	}

	accounts, err := h.accountService.GetUserAccounts(r.Context(), userID)
	if err != nil {
		response.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var responseData []map[string]interface{}
	for _, acc := range accounts {
		responseData = append(responseData, map[string]interface{}{
			"id":         acc.ID,
			"balance":    util.KopeksToRubles(acc.Balance),
			"currency":   acc.Currency,
			"created_at": acc.CreatedAt,
		})
	}

	response.RespondWithJSON(w, http.StatusOK, responseData)
}

func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(string)
	if !ok {
		response.WriteError(w, response.ErrUnauthorized)
		return
	}

	account, err := h.accountService.CreateAccount(r.Context(), userID)
	if err != nil {
		response.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.RespondWithJSON(w, http.StatusOK, map[string]interface{}{
		"id":         account.ID,
		"balance":    util.KopeksToRubles(account.Balance),
		"currency":   account.Currency,
		"created_at": account.CreatedAt,
	})

}
