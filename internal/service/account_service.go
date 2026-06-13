package service

import (
	"bank_app/internal/logger"
	"bank_app/internal/models"
	"bank_app/internal/repository"
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type AccountService struct {
	repo *repository.AccountRepository
	log  *logrus.Entry
}

func NewAccountService(repo *repository.AccountRepository) *AccountService {
	return &AccountService{
		repo: repo,
		log:  logger.GetLogger().WithField("service", "account"),
	}
}

func (s *AccountService) GetUserAccounts(ctx context.Context, userID string) ([]*models.Account, error) {
	log := s.log.WithField("user_id", userID)
	log.Info("Получение списка счетов")
	accounts, err := s.repo.GetAllByUserID(ctx, userID)
	if err != nil {
		log.WithError(err).Error("Ошибка получения списка счетов")
		return nil, err
	}
	log.WithField("count", len(accounts)).Info("Список счетов получен")

	if len(accounts) == 0 {
		return []*models.Account{}, nil
	}
	return accounts, nil
}

func (s *AccountService) CreateAccount(ctx context.Context, userID string) (*models.Account, error) {
	log := s.log.WithField("user_id", userID)
	log.Info("Создание счета")
	account := &models.Account{
		ID:        uuid.New().String(),
		UserID:    userID,
		Balance:   0,
		Currency:  "RUB",
		CreatedAt: time.Now(),
	}

	_, err := s.repo.Create(ctx, account)
	if err != nil {
		log.WithError(err).Error("Ошибка создания счета")
		return nil, err
	}
	log.WithField("account_id", account.ID).Info("Счет успешно создан")
	return account, err
}
