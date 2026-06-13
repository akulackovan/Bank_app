package models

type Analytics struct {
	Month     string  `json:"month"`
	Income    float64 `json:"income"`
	Expenses  float64 `json:"expenses"`
	NetProfit float64 `json:"net_profit"`
}

type CreditLoad struct {
	TotalDebt      int64 `json:"total_debt"`
	MonthlyPayment int64 `json:"monthly_payment"`
	ActiveCredits  int   `json:"active_credits"`
}
