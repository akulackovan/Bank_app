package models

import "time"

type Credit struct {
	ID              string    `json:"id"`
	AccountID       string    `json:"account_id"`
	Amount          int64     `json:"amount"`
	InterestRate    float64   `json:"interest_rate"`
	PenaltyRate     float64   `json:"penalty_rate"`
	TermMonths      int       `json:"term_months"`
	MonthlyPayment  int64     `json:"monthly_payment"`
	RemainingAmount int64     `json:"remaining_amount"`
	CbrKeyRate      float64   `json:"cbr_key_rate"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

const (
	CreditStatusActive = "active"
	CreditStatusClosed = "paid"
)

type IssueCreditInput struct {
	AccountID  string  `json:"account_id" validate:"required,uuid"`
	Amount     float64 `json:"amount" validate:"required,amount"`
	TermMonths int     `json:"term_months" validate:"required,min=1,max=360"`
}

type CreditResponse struct {
	ID              string  `json:"id"`
	AccountID       string  `json:"account_id"`
	Amount          float64 `json:"amount"`
	InterestRate    float64 `json:"interest_rate"`
	PenaltyRate     float64 `json:"penalty_rate"`
	TermMonths      int     `json:"term_months"`
	MonthlyPayment  float64 `json:"monthly_payment"`
	RemainingAmount float64 `json:"remaining_amount"`
	CbrKeyRate      float64 `json:"cbr_key_rate"`
	Status          string  `json:"status"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}
