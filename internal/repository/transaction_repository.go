package repository

import (
	"context"
	"database/sql"

	"bank_app/internal/models"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(ctx context.Context, tx *models.Transaction) (string, error) {
	query := `
        INSERT INTO transactions (id, from_account_id, to_account_id, amount, type, status, description, created_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        RETURNING id`

	var id string
	err := r.db.QueryRowContext(
		ctx,
		query,
		tx.ID,
		tx.FromAccountID,
		tx.ToAccountID,
		tx.Amount,
		tx.Type,
		tx.Status,
		tx.Description,
		tx.CreatedAt,
	).Scan(&id)
	return id, err
}

func (r *TransactionRepository) GetByAccountID(ctx context.Context, accountID string) ([]*models.Transaction, error) {
	query := `
        SELECT id, from_account_id, to_account_id, amount, type, status, description, created_at
        FROM transactions
        WHERE from_account_id = $1
        ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []*models.Transaction
	for rows.Next() {
		var tx models.Transaction
		err := rows.Scan(
			&tx.ID,
			&tx.FromAccountID,
			&tx.ToAccountID,
			&tx.Amount,
			&tx.Type,
			&tx.Status,
			&tx.Description,
			&tx.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, &tx)
	}
	return transactions, nil
}

func (r *TransactionRepository) GetByUserID(ctx context.Context, userID string) ([]*models.Transaction, error) {
	query := `
        SELECT t.id, t.from_account_id, t.to_account_id, t.amount, t.type, t.status, t.description, t.created_at
        FROM transactions t
        JOIN accounts a ON a.id = t.from_account_id OR a.id = t.to_account_id
        WHERE a.user_id = $1
        GROUP BY t.id
        ORDER BY t.created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []*models.Transaction
	for rows.Next() {
		var tx models.Transaction
		err := rows.Scan(
			&tx.ID,
			&tx.FromAccountID,
			&tx.ToAccountID,
			&tx.Amount,
			&tx.Type,
			&tx.Status,
			&tx.Description,
			&tx.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, &tx)
	}
	return transactions, nil
}

func (r *TransactionRepository) GetMonthlyAnalytics(ctx context.Context, userID string, limit int) ([]*models.Analytics, error) {
	query := `
        SELECT 
            TO_CHAR(DATE_TRUNC('month', t.created_at), 'YYYY-MM') as month,
            SUM(CASE 
                WHEN t.to_account_id = a.id AND t.type IN ('replenishment', 'transfer', 'credit_issue')
                THEN t.amount ELSE 0 END) as income,
            SUM(CASE 
                WHEN t.from_account_id = a.id AND t.type IN ('transfer', 'credit_payment')
                THEN t.amount ELSE 0 END) as expenses
        FROM transactions t
        JOIN accounts a ON a.id = t.from_account_id OR a.id = t.to_account_id
        WHERE a.user_id = $1 AND t.status = 'completed'
        GROUP BY DATE_TRUNC('month', t.created_at)
        ORDER BY month DESC
        LIMIT $2`

	rows, err := r.db.QueryContext(ctx, query, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*models.Analytics
	for rows.Next() {
		var a models.Analytics
		var month string
		err := rows.Scan(&month, &a.Income, &a.Expenses)
		if err != nil {
			return nil, err
		}
		a.Month = month
		a.Income = float64(a.Income) / 100
		a.Expenses = float64(a.Expenses) / 100
		a.NetProfit = a.Income - a.Expenses
		result = append(result, &a)
	}
	return result, nil
}
