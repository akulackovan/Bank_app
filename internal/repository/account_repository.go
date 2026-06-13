package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"bank_app/internal/logger"
	"bank_app/internal/models"

	"github.com/sirupsen/logrus"
)

type AccountRepository struct {
	db  *sql.DB
	log *logrus.Entry
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{
		db:  db,
		log: logger.GetLogger().WithField("repository", "account"),
	}
}

func (r *AccountRepository) Create(ctx context.Context, account *models.Account) (string, error) {
	query := `
    INSERT INTO accounts (id, user_id, balance, created_at)
    VALUES ($1, $2, $3, $4)
    RETURNING id`

	var id string
	err := r.db.QueryRowContext(ctx,
		query,
		account.ID,
		account.UserID,
		0,
		account.CreatedAt,
	).Scan(&id)

	if err != nil {
		return "", err
	}
	return id, nil
}

func (r *AccountRepository) GetByID(ctx context.Context, id string) (*models.Account, error) {
	query := `SELECT id, user_id, balance, currency, created_at 
	          FROM accounts WHERE id = $1`

	var account models.Account
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&account.ID,
		&account.UserID,
		&account.Balance,
		&account.Currency,
		&account.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, err
	}

	return &account, nil
}

func (r *AccountRepository) GetAllByUserID(ctx context.Context, userID string) ([]*models.Account, error) {
	query := `SELECT id, user_id, balance, currency, created_at  
	          FROM accounts WHERE user_id = $1 ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*models.Account
	for rows.Next() {
		var account models.Account
		err := rows.Scan(
			&account.ID,
			&account.UserID,
			&account.Balance,
			&account.Currency,
			&account.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, &account)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return accounts, nil
}

func (r *AccountRepository) Transfer(ctx context.Context, fromID, toID string, amount int64, transaction *models.Transaction) error {
	log := r.log.WithFields(logrus.Fields{
		"from_id": fromID,
		"to_id":   toID,
		"amount":  amount,
	})
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		log.WithError(err).Error("Ошибка начала транзакции")
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		"UPDATE accounts SET balance = balance - $1, updated_at = $2 WHERE id = $3",
		amount, time.Now(), fromID)
	if err != nil {
		log.WithError(err).Error("Ошибка списания средств")
		return err
	}

	_, err = tx.ExecContext(ctx,
		"UPDATE accounts SET balance = balance + $1, updated_at = $2 WHERE id = $3",
		amount, time.Now(), toID)
	if err != nil {
		log.WithError(err).Error("Ошибка зачисления средств")
		return err
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO transactions (id, from_account_id, to_account_id, amount, type, status, description, created_at)
         VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		transaction.ID,
		transaction.FromAccountID,
		transaction.ToAccountID,
		transaction.Amount,
		transaction.Type,
		transaction.Status,
		transaction.Description,
		transaction.CreatedAt,
	)
	if err != nil {
		log.WithError(err).Error("Ошибка создания транзакции")
		return err
	}

	if err := tx.Commit(); err != nil {
		log.WithError(err).Error("Ошибка коммита транзакции")
		return err
	}

	log.Info("Перевод выполнен успешно")
	return nil
}

func (r *AccountRepository) GetAccountByIDWithLock(ctx context.Context, id string) (*models.Account, error) {
	query := `SELECT id, user_id, balance, currency, created_at 
              FROM accounts WHERE id = $1 FOR UPDATE`

	var account models.Account
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&account.ID,
		&account.UserID,
		&account.Balance,
		&account.Currency,
		&account.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &account, err
}

func (r *AccountRepository) AddToBalance(ctx context.Context, accountID string, amount int64) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE accounts SET balance = balance + $1, updated_at = $2 WHERE id = $3",
		amount, time.Now(), accountID)
	return err
}

func (r *AccountRepository) ReplenishWithTx(ctx context.Context, accountID string, amount int64, transaction *models.Transaction) error {
	log := r.log.WithFields(logrus.Fields{
		"account_id":  accountID,
		"amount":      amount,
		"transaction": transaction.ID,
	})
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		log.WithError(err).Error("Ошибка начала транзакции")
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		"UPDATE accounts SET balance = balance + $1, updated_at = NOW() WHERE id = $2",
		amount, accountID)
	if err != nil {
		log.WithError(err).Error("Ошибка установки баланса")
		return err
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO transactions (id, from_account_id, to_account_id, amount, type, status, description, created_at)
         VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		transaction.ID,
		transaction.FromAccountID,
		transaction.ToAccountID,
		transaction.Amount,
		transaction.Type,
		transaction.Status,
		transaction.Description,
		transaction.CreatedAt,
	)
	if err != nil {
		log.WithError(err).Error("Ошибка создания транзакции")
		return err
	}

	if err := tx.Commit(); err != nil {
		log.WithError(err).Error("Ошибка коммита транзакции")
		return err
	}

	log.Info("Перевод выполнен успешно")
	return nil
}
