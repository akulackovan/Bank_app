package app

import (
	"bank_app/internal/util"
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"

	"bank_app/internal/config"
	"bank_app/internal/handler"
	"bank_app/internal/logger"
	"bank_app/internal/middleware"
	"bank_app/internal/repository"
	"bank_app/internal/service"
)

func Run() {
	cfg := config.LoadConfig()

	logger.InitLogger()
	log := logger.GetLogger()

	if err := util.InitEncryption(cfg.EncryptionKey); err != nil {
		log.WithError(err).Fatal("Не удалось инициализировать шифрование")
		return
	}

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.WithError(err).Fatal("Не удалось открыть БД")
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.WithError(err).Fatal("Не удалось открыть БД")
	}

	log.Info("Сервер запускается")

	userRepo := repository.NewUserRepository(db)
	jwtService := middleware.NewJWTService(cfg.JWTSecret, cfg.JWTExpirationHours, userRepo)

	userService := service.NewUserService(userRepo, jwtService)
	userHandler := handler.NewUserHandler(userService)
	accountRepo := repository.NewAccountRepository(db)
	accountService := service.NewAccountService(accountRepo)
	accountHandler := handler.NewAccountHandler(accountService)
	cardRepo := repository.NewCardRepository(db)
	cardService := service.NewCardService(cardRepo, accountRepo, cfg.HMACSecret)
	cardHandler := handler.NewCardHandler(cardService)
	transactionRepo := repository.NewTransactionRepository(db)
	transferService := service.NewTransferService(accountRepo, transactionRepo)
	transferHandler := handler.NewTransferHandler(transferService)
	scheduleRepo := repository.NewPaymentScheduleRepository(db)
	creditRepo := repository.NewCreditRepository(db)
	creditService := service.NewCreditService(creditRepo, scheduleRepo, accountRepo, transactionRepo, cfg.BankRateMargin)
	creditHandler := handler.NewCreditHandler(creditService)
	analyticsService := service.NewAnalyticsService(transactionRepo, scheduleRepo, accountRepo)
	analyticsHandler := handler.NewAnalyticsHandler(analyticsService)
	notificationService := service.NewNotificationService(cfg.SMTPHost, cfg.SMTPUsername, cfg.SMTPPassword)
	schedulerService := service.NewSchedulerService(scheduleRepo, accountRepo, creditRepo, transactionRepo, userRepo, notificationService)

	router := mux.NewRouter()
	router.Use(middleware.LoggingMiddleware)

	router.HandleFunc("/api/register", userHandler.Register).Methods("POST")
	router.HandleFunc("/api/login", userHandler.Login).Methods("POST")

	protected := router.PathPrefix("/api").Subrouter()
	protected.Use(jwtService.AuthMiddleware)
	protected.HandleFunc("/profile", userHandler.GetProfile).Methods("GET")
	protected.HandleFunc("/accounts", accountHandler.GetAccounts).Methods("GET")
	protected.HandleFunc("/accounts", accountHandler.CreateAccount).Methods("POST")
	protected.HandleFunc("/cards", cardHandler.GetCards).Methods("GET")
	protected.HandleFunc("/cards", cardHandler.CreateCard).Methods("POST")
	protected.HandleFunc("/transfer", transferHandler.Transfer).Methods("POST")
	protected.HandleFunc("/replenish", transferHandler.Replenish).Methods("POST")
	protected.HandleFunc("/payment", transferHandler.Withdraw).Methods("POST")
	protected.HandleFunc("/transactions", transferHandler.GetTransactionHistory).Methods("GET")
	protected.HandleFunc("/credits", creditHandler.IssueCredit).Methods("POST")
	protected.HandleFunc("/credits", creditHandler.GetCredits).Methods("GET")
	protected.HandleFunc("/credits/{creditId}/schedule", creditHandler.GetSchedule).Methods("GET")
	protected.HandleFunc("/credits/{creditId}/pay", creditHandler.PayCredit).Methods("POST")
	protected.HandleFunc("/analytics", analyticsHandler.GetAnalytics).Methods("GET")
	protected.HandleFunc("/accounts/{accountId}/predict", analyticsHandler.PredictBalance).Methods("GET")
	go startScheduler(schedulerService)

	log.WithField("port", cfg.ServerPort).Info("Сервер успешно запущен")
	log.Fatal(http.ListenAndServe(":"+cfg.ServerPort, router))

}

func startScheduler(schedulerService *service.SchedulerService) {
	log := logger.GetLogger()

	ticker := time.NewTicker(12 * time.Hour)
	log.Info("Шедулер запущен, проверка каждые 12 часов")

	if err := schedulerService.ProcessExpiredPayments(context.Background()); err != nil {
		log.WithError(err).Error("Ошибка при первом запуске шедулера")
	}
	for range ticker.C {
		if err := schedulerService.ProcessExpiredPayments(context.Background()); err != nil {
			log.WithError(err).Error("Ошибка шедулера")
		}
	}
}
