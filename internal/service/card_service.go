package service

import (
	"bank_app/internal/logger"
	"bank_app/internal/models"
	"bank_app/internal/repository"
	"context"
	"errors"

	"github.com/sirupsen/logrus"
)

type CardService struct {
	cardRepo    *repository.CardRepository
	accountRepo *repository.AccountRepository
	hmacSecret  string
	log         *logrus.Entry
}

func NewCardService(
	cardRepo *repository.CardRepository,
	accountRepo *repository.AccountRepository,
	hmacSecret string,
) *CardService {
	return &CardService{
		cardRepo:    cardRepo,
		accountRepo: accountRepo,
		hmacSecret:  hmacSecret,
		log:         logger.GetLogger().WithField("service", "card"),
	}
}

func (s *CardService) GetUserCards(ctx context.Context, userID string) ([]*models.Card, error) {
	log := s.log.WithFields(logrus.Fields{
		"user_id": userID,
	})
	log.Info("Получение карт пользователя")

	accounts, err := s.accountRepo.GetAllByUserID(ctx, userID)
	if err != nil {
		log.WithError(err).Error("Ошибка получения счетов пользователя")
		return nil, err
	}

	if len(accounts) == 0 {
		log.Info("У пользователя отсутствуют счета")
		return []*models.Card{}, nil
	}

	accountIDs := make([]string, len(accounts))
	for i, acc := range accounts {
		accountIDs[i] = acc.ID
	}

	cards, err := s.cardRepo.GetByAccountIDs(ctx, accountIDs)
	if err != nil {
		log.WithError(err).Error("Ошибка получения карт пользователя")
		return nil, err
	}
	log.Info("Список карт получен")

	return cards, nil
}

func (s *CardService) GenerateCard(ctx context.Context, userID, accountID string) (*models.Card, string, string, error) {
	log := s.log.WithFields(logrus.Fields{
		"user_id":    userID,
		"account_id": accountID,
	})
	log.Info("Генерация карты пользователя")

	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		log.WithError(err).Error("Ошибка получения счетов пользователя")
		return nil, "", "", err
	}
	if account == nil {
		log.WithError(err).Error("Счет не найден")
		return nil, "", "", errors.New("счет не найден")
	}
	if account.UserID != userID {
		log.WithError(err).Error("Счет не принадлежит пользователю")
		return nil, "", "", errors.New("счет не принадлежит пользователю")
	}
	card, number, cvv, err := GenerateCardData(accountID, s.hmacSecret)
	if err != nil {
		log.WithError(err).Error("Ошибка генерации данных карты")
		return nil, "", "", err
	}

	id, err := s.cardRepo.Create(ctx, card)
	if err != nil {
		log.WithError(err).Error("Ошибка создания карты")
		return nil, "", "", err
	}
	card.ID = id
	log.Info("Карта создана")

	return card, number, cvv, nil

}
