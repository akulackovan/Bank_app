package repository

import (
	"context"
	"database/sql"

	"bank_app/internal/models"
)

type CardRepository struct {
	db *sql.DB
}

func NewCardRepository(db *sql.DB) *CardRepository {
	return &CardRepository{db: db}
}

func (r *CardRepository) Create(ctx context.Context, card *models.Card) (string, error) {
	query := `
        INSERT INTO cards (id, accounts_id, last_four, cvv_hash, hmac_signature, encrypted_data, expiry, created_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        RETURNING id`

	var id string
	err := r.db.QueryRowContext(
		ctx,
		query,
		card.ID,
		card.AccountID,
		card.LastFour,
		card.CVVHash,
		card.HMACSignature,
		card.EncryptedData,
		card.Expiry,
		card.CreatedAt,
	).Scan(&id)

	if err != nil {
		return "", err
	}
	return id, nil
}

func (r *CardRepository) GetByAccountIDs(ctx context.Context, accountIDs []string) ([]*models.Card, error) {
	if len(accountIDs) == 0 {
		return []*models.Card{}, nil
	}

	query := `SELECT id, accounts_id, last_four, expiry, created_at 
              FROM cards WHERE accounts_id = ANY($1::uuid[])`

	rows, err := r.db.QueryContext(ctx, query, accountIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []*models.Card
	for rows.Next() {
		var card models.Card
		err := rows.Scan(
			&card.ID,
			&card.AccountID,
			&card.LastFour,
			&card.Expiry,
			&card.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		cards = append(cards, &card)
	}

	return cards, nil
}
