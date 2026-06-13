package service

import (
	"bank_app/internal/logger"
	"bank_app/internal/models"
	"bank_app/internal/repository"
	"bank_app/internal/util"
	"context"
	"errors"

	"github.com/sirupsen/logrus"
)

type AnalyticsService struct {
	txRepo       *repository.TransactionRepository
	scheduleRepo *repository.PaymentScheduleRepository
	accountRepo  *repository.AccountRepository
	log          *logrus.Entry
}

func NewAnalyticsService(
	txRepo *repository.TransactionRepository,
	scheduleRepo *repository.PaymentScheduleRepository,
	accountRepo *repository.AccountRepository,
) *AnalyticsService {
	return &AnalyticsService{
		txRepo:       txRepo,
		scheduleRepo: scheduleRepo,
		accountRepo:  accountRepo,
		log:          logger.GetLogger().WithField("service", "analytics"),
	}
}

func (s *AnalyticsService) GetMonthlyAnalytics(ctx context.Context, userID string) ([]*models.Analytics, error) {
	log := s.log.WithField("user_id", userID)
	log.Info("Получение месячной аналитики")
	analytics, err := s.txRepo.GetMonthlyAnalytics(ctx, userID, 3)
	if err != nil {
		log.WithError(err).Error("Ошибка получения аналитики")
		return nil, err
	}

	log.WithField("count", len(analytics)).Info("Аналитика получена")
	return analytics, nil
}

func (s *AnalyticsService) PredictBalance(ctx context.Context, userID, accountID string, days int) (float64, error) {
	log := s.log.WithFields(logrus.Fields{
		"user_id":    userID,
		"account_id": accountID,
		"days":       days,
	})
	log.Info("Прогнозирование баланса")
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		log.WithError(err).Error("Ошибка получения счета")
		return 0, err
	}
	if account == nil {
		log.Warn("Счет не найден")
		return 0, errors.New("счет не найден")
	}
	if account.UserID != userID {
		log.Warn("Попытка доступа к чужому счету")
		return 0, errors.New("счет не принадлежит пользователю")
	}

	upcoming, err := s.scheduleRepo.GetUpcomingPaymentsSum(ctx, accountID, days)
	if err != nil {
		log.WithError(err).Error("Ошибка получения будущих платежей")
		return 0, err
	}

	forecast := util.KopeksToRubles(account.Balance - upcoming)

	log.WithFields(logrus.Fields{
		"current_balance": util.KopeksToRubles(account.Balance),
		"upcoming":        util.KopeksToRubles(upcoming),
		"forecast":        forecast,
	}).Info("Прогноз баланса рассчитан")
	return forecast, nil
}
