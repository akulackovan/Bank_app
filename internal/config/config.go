package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL        string
	JWTSecret          string
	JWTExpirationHours time.Duration
	ServerPort         string
	Environment        string
	HMACSecret         string
	SMTPHost           string
	SMTPUsername       string
	SMTPPassword       string
	BankRateMargin     float64
	EncryptionKey      string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	jwtExpHours, _ := strconv.Atoi(getEnv("JWT_EXPIRATION_HOURS", "24"))
	bankRateMargin, err := strconv.ParseFloat(getEnv("BANK_RATE", "4.0"), 64)
	if err != nil {
		bankRateMargin = 4.0
	}

	config := &Config{
		DatabaseURL:        getEnv("DATABASE_URL", "user=postgres password=postgres dbname=bank_app host=localhost port=5432 sslmode=disable"),
		JWTSecret:          getEnv("JWT_SECRET", "default-secret-key-change-me"),
		JWTExpirationHours: time.Duration(jwtExpHours) * time.Hour,
		ServerPort:         getEnv("SERVER_PORT", "8080"),
		HMACSecret:         getEnv("HMAC_SECRET", "default-secret-key-change-me"),
		SMTPHost:           getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPUsername:       getEnv("SMTP_USERNAME", "your-email@gmail.com"),
		SMTPPassword:       getEnv("SMTP_PASSWORD", "your-password"),
		BankRateMargin:     bankRateMargin,
		EncryptionKey:      getEnv("ENCRYPTION_KEY", "01234567890123456789012345678901")}

	return config
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
