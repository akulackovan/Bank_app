package models

import "time"

type PaymentSchedule struct {
	ID            string    `json:"id"`
	CreditID      string    `json:"credit_id"`
	TransactionID *string   `json:"transaction_id,omitempty"`
	DueDate       time.Time `json:"due_date"`
	Amount        int64     `json:"amount"`
	Principal     int64     `json:"principal"`
	Interest      int64     `json:"interest"`
	Penalty       int64     `json:"penalty"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

const (
	PaymentStatusPending = "pending"
	PaymentStatusPaid    = "paid"
	PaymentStatusExpired = "expired"
)

type PaymentScheduleResponse struct {
	ID            string  `json:"id"`
	CreditID      string  `json:"credit_id"`
	TransactionID *string `json:"transaction_id,omitempty"`
	DueDate       string  `json:"due_date"`
	Amount        float64 `json:"amount"`
	Principal     float64 `json:"principal"`
	Interest      float64 `json:"interest"`
	Penalty       float64 `json:"penalty"`
	Status        string  `json:"status"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}
