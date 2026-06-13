package service

import (
	"bank_app/internal/logger"
	"bank_app/internal/models"
	"bank_app/internal/repository"
	"context"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type CreditService struct {
	creditRepo   *repository.CreditRepository
	scheduleRepo *repository.PaymentScheduleRepository
	accountRepo  *repository.AccountRepository
	txRepo       *repository.TransactionRepository
	bankRate     float64
	log          *logrus.Entry
}

func NewCreditService(
	creditRepo *repository.CreditRepository,
	scheduleRepo *repository.PaymentScheduleRepository,
	accountRepo *repository.AccountRepository,
	txRepo *repository.TransactionRepository,
	bankRate float64,
) *CreditService {
	return &CreditService{
		creditRepo:   creditRepo,
		scheduleRepo: scheduleRepo,
		accountRepo:  accountRepo,
		txRepo:       txRepo,
		bankRate:     bankRate,
		log:          logger.GetLogger().WithField("service", "credit"),
	}
}

func (s *CreditService) IssueCredit(ctx context.Context, userID, accountID string, amount int64, termMonths int) error {
	log := s.log.WithFields(logrus.Fields{
		"user_id":    userID,
		"account_id": accountID,
		"amount":     amount,
		"termMonths": termMonths,
	})
	log.Info("Создание кредита")

	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		log.WithError(err).Error("Ошибка получения счетов пользователя")
		return err
	}
	if account == nil {
		log.WithError(err).Error("Счет не найден")
		return errors.New("счет не найден")
	}
	if account.UserID != userID {
		log.WithError(err).Error("Счет не принадлежит пользователю")
		return errors.New("счет не принадлежит пользователю")
	}

	cbrRate, err := GetCentralBankRate()
	if err != nil {
		log.WithError(err).Error("Ошибка получения ставки ЦБ")
		return err
	}
	rate := cbrRate + s.bankRate

	monthlyPayment, err := CalculateAnnuityPayment(amount, termMonths, rate)
	if err != nil {
		log.WithError(err).Error("Ошибка расчета кредита")
		return err
	}

	credit := &models.Credit{
		ID:              uuid.New().String(),
		AccountID:       accountID,
		Amount:          amount,
		CbrKeyRate:      cbrRate,
		InterestRate:    rate,
		PenaltyRate:     10.0,
		TermMonths:      termMonths,
		MonthlyPayment:  monthlyPayment,
		RemainingAmount: amount,
		Status:          models.CreditStatusActive,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	schedules := GeneratePaymentSchedule(credit.ID, amount, monthlyPayment, rate, termMonths, time.Now().Format("2006-01-02"))

	err = s.creditRepo.IssueCreditWithTx(ctx, credit, schedules, accountID, amount)
	if err != nil {
		log.WithError(err).Error("Ошибка записи кредита")
		return err
	}
	log.Info("Кредит создан")

	return err
}

func (s *CreditService) GetSchedule(ctx context.Context, creditID, userID string) ([]*models.PaymentScheduleResponse, error) {
	log := s.log.WithFields(logrus.Fields{
		"user_id":  userID,
		"creditID": creditID,
	})
	log.Info("Получение расписания кредита")
	credit, err := s.creditRepo.GetByID(ctx, creditID)
	if err != nil {
		log.WithError(err).Error("Ошибка получения кредита пользователя")
		return nil, err
	}
	if credit == nil {
		log.WithError(err).Error("Кредит не найден")
		return nil, errors.New("кредит не найден")
	}

	account, err := s.accountRepo.GetByID(ctx, credit.AccountID)
	if err != nil {
		log.WithError(err).Error("Ошибка получения счета")
		return nil, err
	}
	if account == nil || account.UserID != userID {
		log.WithError(err).Error("Кредит не пренадлежит пользователю")
		return nil, errors.New("доступ запрещен")
	}

	schedules, err := s.scheduleRepo.GetPaymentScheduleByCreditID(ctx, creditID)
	if err != nil {
		log.WithError(err).Error("Данные расписания не получены")
		return nil, err
	}

	var response []*models.PaymentScheduleResponse
	for _, sched := range schedules {
		response = append(response, &models.PaymentScheduleResponse{
			ID:            sched.ID,
			CreditID:      sched.CreditID,
			TransactionID: sched.TransactionID,
			DueDate:       sched.DueDate.Format("2006-01-02"),
			Amount:        float64(sched.Amount) / 100,
			Principal:     float64(sched.Principal) / 100,
			Interest:      float64(sched.Interest) / 100,
			Penalty:       float64(sched.Penalty) / 100,
			Status:        sched.Status,
			CreatedAt:     sched.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:     sched.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	log.Info("Расписание платежей получено")

	return response, nil
}

func (s *CreditService) PayCredit(ctx context.Context, creditID, userID string) error {
	log := s.log.WithFields(logrus.Fields{
		"user_id":  userID,
		"creditID": creditID,
	})
	log.Info("Оплата кредита")

	payment, err := s.scheduleRepo.GetNextPendingPaymentByCreditID(ctx, creditID)
	if err != nil {
		return err
	}
	if payment == nil {
		log.WithError(err).Error("Платежи не найдены")
		return errors.New("платежи не найдены")
	}

	credit, err := s.creditRepo.GetByID(ctx, payment.CreditID)
	if err != nil {
		return err
	}
	account, err := s.accountRepo.GetByID(ctx, credit.AccountID)
	if err != nil || account.UserID != userID {
		log.WithError(err).Error("Кредит не пренадлежит пользователю")
		return errors.New("доступ запрещен")
	}

	if payment.Status == models.PaymentStatusPaid {
		log.WithError(err).Error("Платеж уже обработан")
		return errors.New("платеж уже обработан")
	}

	if account.Balance < payment.Amount+payment.Penalty {
		log.WithError(err).Error("Недостаточно средств")
		return errors.New("недостаточно средств")
	}

	transactionID := uuid.New().String()
	err = s.scheduleRepo.ProcessExpiredPayment(ctx, payment.ID, account.ID, payment.Amount+payment.Penalty, transactionID, credit.ID, payment.Principal)
	if err != nil {
		log.WithError(err).Error("Ошибка оплаты кредита")
		return err
	}
	log.Info("Часть кредита оплачена")

	return nil
}

func CalculateAnnuityPayment(amount int64, months int, rate float64) (int64, error) {

	monthlyRate := rate / 100 / 12

	if monthlyRate == 0 {
		return int64(math.Round(float64(amount) / float64(months))), nil
	}

	pow := math.Pow(1+monthlyRate, float64(months))
	numerator := monthlyRate * pow
	denominator := pow - 1

	payment := float64(amount) * numerator / denominator

	return int64(math.Round(payment)), nil
}

func GeneratePaymentSchedule(creditID string, amount int64, monthlyPayment int64, annualRate float64, months int, startDate string) []*models.PaymentSchedule {
	schedules := make([]*models.PaymentSchedule, 0, months)

	remaining := amount
	monthlyRate := annualRate / 100 / 12

	for i := 1; i <= months; i++ {
		interest := int64(math.Round(float64(remaining) * monthlyRate))

		var principal int64
		var currentPayment int64

		if i == months || (monthlyPayment-interest) > remaining {
			principal = remaining
			currentPayment = principal + interest
		} else {
			principal = monthlyPayment - interest
			currentPayment = monthlyPayment
		}

		if principal > remaining {
			principal = remaining
		}
		schedules = append(schedules, &models.PaymentSchedule{
			ID:        uuid.New().String(),
			CreditID:  creditID,
			DueDate:   addMonthsToDate(startDate, i),
			Amount:    currentPayment,
			Principal: principal,
			Interest:  interest,
			Penalty:   0,
			Status:    models.PaymentStatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		})

		remaining -= principal
		if remaining < 0 {
			remaining = 0
		}
	}

	return schedules
}

func addMonthsToDate(startDate string, months int) time.Time {
	t, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		t = time.Now()
	}
	return t.AddDate(0, months, 0)
}

func (s *CreditService) GetCredits(ctx context.Context, userID string) ([]*models.CreditResponse, error) {
	log := s.log.WithField("user_id", userID)
	log.Info("Получение списка кредитов")
	credits, err := s.creditRepo.GetCreditsByUserID(ctx, userID)
	if err != nil {
		log.WithError(err).Error("Ошибка получения кредитов")
		return nil, err
	}
	log.WithField("count", len(credits)).Info("Список кредитов получен")

	var response []*models.CreditResponse
	for _, c := range credits {
		response = append(response, &models.CreditResponse{
			ID:              c.ID,
			AccountID:       c.AccountID,
			Amount:          float64(c.Amount) / 100,
			InterestRate:    c.InterestRate,
			PenaltyRate:     c.PenaltyRate,
			TermMonths:      c.TermMonths,
			MonthlyPayment:  float64(c.MonthlyPayment) / 100,
			RemainingAmount: float64(c.RemainingAmount) / 100,
			CbrKeyRate:      c.CbrKeyRate,
			Status:          c.Status,
			CreatedAt:       c.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:       c.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return response, nil
}
