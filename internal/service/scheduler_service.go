package service

import (
	"bank_app/internal/logger"
	"bank_app/internal/repository"
	"bank_app/internal/util"
	"context"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type SchedulerService struct {
	scheduleRepo        *repository.PaymentScheduleRepository
	accountRepo         *repository.AccountRepository
	creditRepo          *repository.CreditRepository
	txRepo              *repository.TransactionRepository
	userRepo            *repository.UserRepository
	notificationService *NotificationService
	log                 *logrus.Entry
}

func NewSchedulerService(
	scheduleRepo *repository.PaymentScheduleRepository,
	accountRepo *repository.AccountRepository,
	creditRepo *repository.CreditRepository,
	txRepo *repository.TransactionRepository,
	userRepo *repository.UserRepository,
	notificationService *NotificationService,
) *SchedulerService {
	return &SchedulerService{
		scheduleRepo:        scheduleRepo,
		accountRepo:         accountRepo,
		creditRepo:          creditRepo,
		txRepo:              txRepo,
		userRepo:            userRepo,
		notificationService: notificationService,
		log:                 logger.GetLogger().WithField("service", "scheduler"),
	}
}

func (s *SchedulerService) ProcessExpiredPayments(ctx context.Context) error {
	log := s.log
	log.Info("Запуск проверки просроченных платежей")

	expired, err := s.scheduleRepo.GetExpiredPayments(ctx)
	if err != nil {
		log.WithError(err).Error("Ошибка получения просроченных платежей")
		return err
	}

	if len(expired) == 0 {
		log.Info("Просроченных платежей нет")
		return nil
	}

	log.WithField("count", len(expired)).Info("Найдены просроченные платежи")

	for _, payment := range expired {
		credit, err := s.creditRepo.GetByID(ctx, payment.CreditID)
		if err != nil {
			log.WithError(err).WithField("credit_id", payment.CreditID).Error("Ошибка получения кредита")
			continue
		}
		if credit == nil {
			log.WithField("credit_id", payment.CreditID).Warn("Кредит не найден")
			continue
		}

		account, err := s.accountRepo.GetByID(ctx, credit.AccountID)
		if err != nil {
			log.WithError(err).WithField("credit_id", payment.CreditID).Error("Ошибка получения счета")
			continue
		}
		if account == nil {
			log.WithField("account_id", credit.AccountID).Warn("Счет не найден")
			continue
		}

		if account.Balance >= payment.Amount {
			transactionID := uuid.New().String()
			err = s.scheduleRepo.ProcessExpiredPayment(ctx, payment.ID, account.ID, payment.Amount, transactionID, credit.ID, payment.Principal)
			if err != nil {
				log.WithError(err).WithField("payment_id", payment.ID).Error("Ошибка обработки платежа")
				continue
			}

			user, err := s.userRepo.GetByID(ctx, account.UserID)
			if err == nil && user != nil {
				s.notificationService.SendPaymentEmail(user.Email, "Автоплатеж успешно проведен", util.KopeksToRubles(payment.Amount))
			}
			log.WithFields(map[string]interface{}{
				"payment_id":     payment.ID,
				"account_id":     account.ID,
				"amount":         float64(payment.Amount) / 100,
				"transaction_id": transactionID,
			}).Info("Платеж успешно списан")
		} else {
			penalty := int64(credit.PenaltyRate * float64(payment.Amount) / 100)
			err = s.scheduleRepo.MarkAsExpiredWithTx(ctx, payment.ID, penalty)
			if err != nil {

				log.WithError(err).WithField("payment_id", payment.ID).Error("Ошибка отметки просрочки")
				continue
			}
			user, err := s.userRepo.GetByID(ctx, account.UserID)
			if err == nil && user != nil {
				s.notificationService.SendPaymentEmail(user.Email, "Начислен штраф", util.KopeksToRubles(penalty))
			}
			log.WithFields(map[string]interface{}{
				"payment_id": payment.ID,
				"amount":     float64(payment.Amount) / 100,
				"penalty":    float64(penalty) / 100,
			}).Warn("Платеж просрочен, начислен штраф")

		}

	}

	return nil
}
