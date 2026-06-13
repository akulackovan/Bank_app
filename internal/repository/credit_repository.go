package repository

import (
	"bank_app/internal/logger"
	"context"
	"database/sql"
	"time"

	"bank_app/internal/models"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type CreditRepository struct {
	db  *sql.DB
	log *logrus.Entry
}

func NewCreditRepository(db *sql.DB) *CreditRepository {
	return &CreditRepository{
		db:  db,
		log: logger.GetLogger().WithField("repository", "credit"),
	}
}

func (r *CreditRepository) GetByID(ctx context.Context, id string) (*models.Credit, error) {
	query := `SELECT id, account_id, amount, interest_rate, penalty_rate, term_months, monthly_payment, remaining_amount, status, created_at, updated_at
              FROM credits WHERE id = $1`

	var credit models.Credit
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&credit.ID,
		&credit.AccountID,
		&credit.Amount,
		&credit.InterestRate,
		&credit.PenaltyRate,
		&credit.TermMonths,
		&credit.MonthlyPayment,
		&credit.RemainingAmount,
		&credit.Status,
		&credit.CreatedAt,
		&credit.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &credit, err
}

func (r *CreditRepository) GetCreditLoad(ctx context.Context, userID string) (*models.CreditLoad, error) {
	query := `
        SELECT 
            COALESCE(SUM(c.remaining_amount), 0) as total_debt,
            COALESCE(SUM(c.monthly_payment), 0) as monthly_payment,
            COUNT(c.id) as active_credits
        FROM credits c
        JOIN accounts a ON a.id = c.account_id
        WHERE a.user_id = $1 AND c.status = 'active'`

	var load models.CreditLoad
	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&load.TotalDebt,
		&load.MonthlyPayment,
		&load.ActiveCredits,
	)
	return &load, err
}

func (r *CreditRepository) IssueCreditWithTx(
	ctx context.Context,
	credit *models.Credit,
	schedules []*models.PaymentSchedule,
	accountID string,
	amount int64,
) error {
	log := logger.GetLogger().WithField("repository", "credit").WithFields(logrus.Fields{
		"credit_id":  credit.ID,
		"account_id": accountID,
		"amount":     amount,
	})
	log.Info("Начало выдачи кредита (транзакция)")
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		log.WithError(err).Error("Ошибка начала транзакции")
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		`INSERT INTO credits (id, account_id, amount, cbr_key_rate, penalty_rate, interest_rate, term_months, monthly_payment, remaining_amount, status, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		credit.ID,
		credit.AccountID,
		credit.Amount,
		credit.CbrKeyRate,
		credit.PenaltyRate,
		credit.InterestRate,
		credit.TermMonths,
		credit.MonthlyPayment,
		credit.RemainingAmount,
		credit.Status,
		credit.CreatedAt,
		credit.UpdatedAt)
	if err != nil {
		log.WithError(err).Error("Ошибка создания кредита")
		return err
	}

	for _, s := range schedules {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO payment_schedules (id, credit_id, due_date, amount, principal, interest, penalty, status, created_at, updated_at)
        	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			s.ID,
			s.CreditID,
			s.DueDate,
			s.Amount,
			s.Principal,
			s.Interest,
			s.Penalty,
			s.Status,
			s.CreatedAt,
			s.UpdatedAt)
		if err != nil {
			log.WithError(err).Error("Ошибка создания расписания")
			return err
		}
	}

	_, err = tx.ExecContext(ctx,
		"UPDATE accounts SET balance = balance + $1 WHERE id = $2",
		amount, accountID)
	if err != nil {
		log.WithError(err).Error("Ошибка добавления средств")
		return err
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO transactions (id, to_account_id, amount, type, status, description, created_at)
         VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		uuid.New().String(), accountID, amount, "credit_issue", "completed", "Выдача кредита", time.Now())
	if err != nil {
		log.WithError(err).Error("Ошибка добавления транзакции")
		return err
	}

	if err := tx.Commit(); err != nil {
		log.WithError(err).Error("Ошибка коммита выдачи кредита")
		return err
	}

	log.Info("Выдача кредита выполнен успешно")
	return nil
}

func (r *CreditRepository) GetCreditsByUserID(ctx context.Context, userID string) ([]*models.Credit, error) {
	query := `
        SELECT c.id, c.account_id, c.amount, c.interest_rate, c.penalty_rate, 
               c.term_months, c.monthly_payment, c.remaining_amount, 
               c.cbr_key_rate, c.status, c.created_at, c.updated_at
        FROM credits c
        JOIN accounts a ON a.id = c.account_id
        WHERE a.user_id = $1
        ORDER BY c.created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var credits []*models.Credit
	for rows.Next() {
		var credit models.Credit
		err := rows.Scan(
			&credit.ID,
			&credit.AccountID,
			&credit.Amount,
			&credit.InterestRate,
			&credit.PenaltyRate,
			&credit.TermMonths,
			&credit.MonthlyPayment,
			&credit.RemainingAmount,
			&credit.CbrKeyRate,
			&credit.Status,
			&credit.CreatedAt,
			&credit.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		credits = append(credits, &credit)
	}
	return credits, nil
}
