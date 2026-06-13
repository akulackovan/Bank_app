package models

import "time"

type Transaction struct {
	ID            string    `json:"id"`
	FromAccountID *string   `json:"from_account_id,omitempty"`
	ToAccountID   *string   `json:"to_account_id,omitempty"`
	Amount        int64     `json:"amount"`
	Type          string    `json:"type"`
	Status        string    `json:"status"`
	Description   *string   `json:"description,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

const (
	TransactionTypePayment       = "payment"
	TransactionTypeTransfer      = "transfer"
	TransactionTypeCreditPayment = "credit_payment"
	TransactionTypeCreditIssue   = "credit_issue"
	TransactionTypeReplenishment = "replenishment"
)

const (
	TransactionStatusPending   = "pending"
	TransactionStatusCompleted = "completed"
	TransactionStatusFailed    = "failed"
	TransactionStatusCancelled = "cancelled"
)

type TransferBetweenAccountInput struct {
	FromAccountID string  `json:"from_account_id" validate:"required,uuid"`
	ToAccountID   string  `json:"to_account_id" validate:"required,uuid"`
	Amount        float64 `json:"amount" validate:"required,amount"`
	Description   string  `json:"description" validate:"max=255"`
}

type TransferInput struct {
	AccountID string  `json:"account_id" validate:"required,uuid"`
	Amount    float64 `json:"amount" validate:"required,amount"`
}
