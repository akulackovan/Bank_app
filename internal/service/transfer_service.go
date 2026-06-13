package service

import (
	"bank_app/internal/logger"
	"context"
	"errors"
	"time"

	"bank_app/internal/models"
	"bank_app/internal/repository"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type TransferService struct {
	accountRepo     *repository.AccountRepository
	transactionRepo *repository.TransactionRepository
	log             *logrus.Entry
}

func NewTransferService(
	accountRepo *repository.AccountRepository,
	transactionRepo *repository.TransactionRepository,
) *TransferService {
	return &TransferService{
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
		log:             logger.GetLogger().WithField("service", "transfer"),
	}
}

func (s *TransferService) Transfer(ctx context.Context, userID, fromID, toID string, amount int64, description string) error {
	log := s.log.WithFields(logrus.Fields{
		"user_id": userID,
		"from_id": fromID,
		"to_id":   toID,
		"amount":  amount,
	})
	log.Info("Начало перевода")
	if fromID == toID {
		log.Warn("Попытка перевода на тот же счет")
		return errors.New("нельзя перевести на тот же счет")
	}

	from, err := s.accountRepo.GetAccountByIDWithLock(ctx, fromID)
	if err != nil {
		log.WithError(err).Error("Ошибка получения счета отправителя")
		return err
	}
	if from == nil {
		log.Error("Счет отправителя не найден")
		return errors.New("счет отправителя не найден")
	}
	if from.UserID != userID {
		log.Warn("Счет отправителя не принадлежит пользователю")
		return errors.New("счет отправителя не принадлежит пользователю")
	}

	to, err := s.accountRepo.GetAccountByIDWithLock(ctx, toID)
	if err != nil {
		log.WithError(err).Error("Ошибка получения счета получателя")
		return err
	}
	if to == nil {
		log.Error("Счет получателя не найден")
		return errors.New("счет получателя не найден")
	}

	if from.Balance < amount {
		log.Warn("Недостаточно средств")
		return errors.New("недостаточно средств")
	}
	transaction := &models.Transaction{
		ID:            uuid.New().String(),
		FromAccountID: &fromID,
		ToAccountID:   &toID,
		Amount:        amount,
		Type:          models.TransactionTypeTransfer,
		Status:        models.TransactionStatusCompleted,
		Description:   &description,
		CreatedAt:     time.Now(),
	}
	err = s.accountRepo.Transfer(ctx, fromID, toID, amount, transaction)
	if err != nil {
		log.WithError(err).Error("Ошибка выполнения перевода")
		return err
	}

	log.Info("Перевод успешно выполнен")
	return err
}

func (s *TransferService) Replenish(ctx context.Context, accountID, userID string, amount int64, isReplenish bool) error {
	log := s.log.WithFields(logrus.Fields{
		"user_id":      userID,
		"account_id":   accountID,
		"amount":       amount,
		"is_replenish": isReplenish,
	})
	action := "пополнение"
	if !isReplenish {
		action = "списание"
	}
	log.Infof("Начало %s", action)
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil || account == nil {
		log.Error("Счет не найден")
		return errors.New("счет не найден")
	}
	if account.UserID != userID {
		log.Warn("Попытка доступа к чужому счету")
		return errors.New("счет отправителя не принадлежит пользователю")
	}
	if !isReplenish && account.Balance < amount {
		log.Warn("Нельзя снять больше, чем лежит на счету")
		return errors.New("нельзя снять больше, чем лежит на счету")
	}
	transaction := &models.Transaction{
		ID:          uuid.New().String(),
		ToAccountID: &accountID,
		Amount:      amount,
		Type:        models.TransactionTypeReplenishment,
		Status:      models.TransactionStatusCompleted,
		CreatedAt:   time.Now(),
	}
	if !isReplenish {
		amount *= -1
	}
	err = s.accountRepo.ReplenishWithTx(ctx, accountID, amount, transaction)
	if err != nil {
		log.WithError(err).Errorf("Ошибка %s", action)
		return err
	}

	log.Infof("%s успешно выполнено", action)
	return err
}

func (s *TransferService) GetUserTransactions(ctx context.Context, userID string) ([]*models.Transaction, error) {
	log := s.log.WithField("user_id", userID)
	log.Info("Получение истории транзакций")

	transactions, err := s.transactionRepo.GetByUserID(ctx, userID)
	if err != nil {
		log.WithError(err).Error("Ошибка получения транзакций")
		return nil, err
	}

	log.WithField("count", len(transactions)).Info("История транзакций получена")
	return transactions, nil
}
