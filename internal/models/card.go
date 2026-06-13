package models

import "time"

type Card struct {
	ID            string    `json:"id"`
	AccountID     string    `json:"account_id"`
	CVVHash       string    `json:"-"`
	HMACSignature string    `json:"-"`
	LastFour      string    `json:"last_four"`
	EncryptedData []byte    `json:"-"`
	Expiry        time.Time `json:"expiry"`
	CreatedAt     time.Time `json:"created_at"`
}

type CardResponse struct {
	ID        string    `json:"id"`
	AccountID string    `json:"account_id"`
	Number    string    `json:"number"`
	Expiry    string    `json:"expiry"`
	CreatedAt time.Time `json:"created_at"`
}
