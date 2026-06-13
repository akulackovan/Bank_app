package repository

import (
	"bank_app/internal/logger"
	"context"
	"database/sql"

	"bank_app/internal/models"

	"github.com/sirupsen/logrus"
)

type PaymentScheduleRepository struct {
	db  *sql.DB
	log *logrus.Entry
}

func NewPaymentScheduleRepository(db *sql.DB) *PaymentScheduleRepository {
	return &PaymentScheduleRepository{
		db:  db,
		log: logger.GetLogger().WithField("repository", "credit"),
	}
}

func (r *PaymentScheduleRepository) GetPaymentScheduleByCreditID(ctx context.Context, creditID string) ([]*models.PaymentSchedule, error) {
	query := `SELECT id, credit_id,transaction_id,  due_date, amount, principal, interest, penalty, status, created_at, updated_at
              FROM payment_schedules WHERE credit_id = $1 ORDER BY due_date`

	rows, err := r.db.QueryContext(ctx, query, creditID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []*models.PaymentSchedule
	for rows.Next() {
		var s models.PaymentSchedule
		err := rows.Scan(
			&s.ID,
			&s.CreditID,
			&s.TransactionID,
			&s.DueDate,
			&s.Amount,
			&s.Principal,
			&s.Interest,
			&s.Penalty,
			&s.Status,
			&s.CreatedAt,
			&s.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		schedules = append(schedules, &s)
	}
	return schedules, nil
}
func (r *PaymentScheduleRepository) GetNextPendingPaymentByCreditID(ctx context.Context, creditID string) (*models.PaymentSchedule, error) {
	query := `SELECT id, credit_id, transaction_id, due_date, amount, principal, interest, penalty, status, created_at, updated_at
              FROM payment_schedules 
              WHERE credit_id = $1 AND status != 'paid'
              ORDER BY due_date ASC 
              LIMIT 1`

	var schedule models.PaymentSchedule
	err := r.db.QueryRowContext(ctx, query, creditID).Scan(
		&schedule.ID,
		&schedule.CreditID,
		&schedule.TransactionID,
		&schedule.DueDate,
		&schedule.Amount,
		&schedule.Principal,
		&schedule.Interest,
		&schedule.Penalty,
		&schedule.Status,
		&schedule.CreatedAt,
		&schedule.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &schedule, nil
}

func (r *PaymentScheduleRepository) GetUpcomingPaymentsSum(ctx context.Context, accountID string, days int) (int64, error) {
	query := `
        SELECT COALESCE(SUM(ps.amount), 0)
        FROM payment_schedules ps
        JOIN credits c ON c.id = ps.credit_id
        WHERE c.account_id = $1 
          AND ps.due_date BETWEEN NOW() AND NOW() + ($2 || ' days')::INTERVAL
          AND ps.status = 'pending'`

	var sum int64
	err := r.db.QueryRowContext(ctx, query, accountID, days).Scan(&sum)
	return sum, err
}

func (r *PaymentScheduleRepository) GetExpiredPayments(ctx context.Context) ([]*models.PaymentSchedule, error) {
	query := `
        SELECT ps.id, ps.credit_id, ps.due_date, 
               ps.amount, ps.principal, ps.interest, ps.penalty, ps.status,
               c.account_id
        FROM payment_schedules ps
        JOIN credits c ON c.id = ps.credit_id
        WHERE ps.due_date < NOW() 
          AND ps.status = 'pending'`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []*models.PaymentSchedule
	for rows.Next() {
		var s models.PaymentSchedule
		var accountID string
		err := rows.Scan(
			&s.ID, &s.CreditID, &s.DueDate,
			&s.Amount, &s.Principal, &s.Interest, &s.Penalty, &s.Status,
			&accountID,
		)
		if err != nil {
			return nil, err
		}
		schedules = append(schedules, &s)
	}
	return schedules, nil
}

func (r *PaymentScheduleRepository) MarkAsExpiredWithTx(
	ctx context.Context,
	paymentID string,
	penalty int64,
) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		"UPDATE payment_schedules SET status = 'expired', penalty = $2, updated_at = NOW() WHERE id = $1",
		paymentID, penalty)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PaymentScheduleRepository) ProcessExpiredPayment(
	ctx context.Context,
	paymentID string,
	accountID string,
	amount int64,
	transactionID string,
	creditID string,
	principal int64,
) error {
	log := logger.GetLogger().WithField("repository", "credit").WithFields(logrus.Fields{
		"payment_id":     paymentID,
		"account_id":     accountID,
		"amount":         amount,
		"transaction_id": transactionID,
		"credit_id":      creditID,
		"principal":      principal,
	})
	log.Info("Начало оплаты кредита")
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		log.WithError(err).Error("Ошибка начала транзакции")
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		"UPDATE accounts SET balance = balance - $1, updated_at = NOW() WHERE id = $2",
		amount, accountID)
	if err != nil {
		log.WithError(err).Error("Ошибка изменения счета")
		return err
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO transactions (id, from_account_id, amount, type, status, description, created_at)
         VALUES ($1, $2, $3, $4, $5, $6, NOW())`,
		transactionID, accountID, amount, "credit_payment", "completed", "Оплата кредита")
	if err != nil {
		log.WithError(err).Error("Ошибка добавления транзакции")
		return err
	}

	_, err = tx.ExecContext(ctx,
		"UPDATE payment_schedules SET status = 'paid', transaction_id = $2, updated_at = NOW() WHERE id = $1",
		paymentID, transactionID)
	if err != nil {
		log.WithError(err).Error("Ошибка изменения расписания")
		return err
	}

	_, err = tx.ExecContext(ctx,
		"UPDATE credits SET remaining_amount = remaining_amount - $2, updated_at = NOW() WHERE id = $1",
		creditID, principal)
	if err != nil {
		log.WithError(err).Error("Ошибка изменения кредита")
		return err
	}

	var remainingCount int
	err = tx.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM payment_schedules WHERE credit_id = $1 AND status != 'paid'",
		creditID).Scan(&remainingCount)
	if err != nil {
		log.WithError(err).Error("Ошибка получения расписания")
		return err
	}
	if remainingCount == 0 {
		_, err = tx.ExecContext(ctx,
			"UPDATE credits SET status = 'paid', updated_at = NOW() WHERE id = $1",
			creditID)
		if err != nil {
			log.WithError(err).Error("Ошибка сравнения выплаченного кредита")
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		log.WithError(err).Error("Ошибка коммита оплаты кредита")
		return err
	}

	log.Info("Оплата кредита выполнена успешно")
	return nil
}
