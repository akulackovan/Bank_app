package service

import (
	"bank_app/internal/logger"
	"bank_app/internal/middleware"
	"bank_app/internal/models"
	"bank_app/internal/repository"
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound       = errors.New("пользователь не найден")
	ErrUserAlreadyExists  = errors.New("пользователь с таким логином уже существует")
	ErrEmailAlreadyExists = errors.New("пользователь с таким email уже существует")
	ErrInvalidPassword    = errors.New("некорректный пароль")
)

type UserService struct {
	repo       *repository.UserRepository
	jwtService *middleware.JWTService
	log        *logrus.Entry
}

func NewUserService(repo *repository.UserRepository, jwtService *middleware.JWTService) *UserService {
	return &UserService{
		repo:       repo,
		jwtService: jwtService,
		log:        logger.GetLogger().WithField("service", "auth"),
	}
}

func (s *UserService) Register(ctx context.Context, username, password, email string) (*models.User, error) {
	log := s.log.WithFields(logrus.Fields{
		"username": username,
		"email":    email,
	})
	log.Info("Регистрация пользователя")

	existingUser, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		log.WithError(err).Error("Ошибка получения пользователя")
		return nil, err
	}
	if existingUser != nil {
		log.Error("Пользователь существует")
		return nil, ErrUserAlreadyExists
	}

	existingEmail, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if existingEmail != nil {
		return nil, ErrEmailAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		ID:           uuid.New().String(),
		Username:     username,
		PasswordHash: string(hashedPassword),
		Email:        email,
		CreatedAt:    time.Now(),
	}

	_, err = s.repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) Login(ctx context.Context, username, password string) (*models.User, string, int, error) {
	user, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return nil, "", http.StatusInternalServerError, err
	}
	if user == nil {
		return nil, "", http.StatusNotFound, ErrUserNotFound
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, "", http.StatusUnauthorized, ErrInvalidPassword
	}

	token, err := s.jwtService.GenerateToken(user.ID, user.Username, user.Email)
	if err != nil {
		return nil, "", http.StatusInternalServerError, err
	}

	return user, token, http.StatusOK, nil
}

func (s *UserService) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}
