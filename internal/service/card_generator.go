package service

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"bank_app/internal/models"
	"bank_app/internal/util"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func GenerateCardData(accountID, secretKeyHMAC string) (*models.Card, string, string, error) {
	number := generateCardNumber()
	cvv := fmt.Sprintf("%03d", rand.Intn(900)+100)

	cvvHash, err := bcrypt.GenerateFromPassword(fmt.Appendf(nil, "%03d", cvv), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", "", err
	}

	encryptedNumber, err := util.EncryptPGP(number)
	if err != nil {
		return nil, "", "", err
	}

	hmacSignature := util.CreateHMAC(number, secretKeyHMAC)

	return &models.Card{
		ID:            uuid.New().String(),
		AccountID:     accountID,
		LastFour:      number[len(number)-4:],
		CVVHash:       string(cvvHash),
		EncryptedData: []byte(encryptedNumber),
		HMACSignature: hmacSignature,
		Expiry:        time.Now().AddDate(3, 0, 0),
		CreatedAt:     time.Now(),
	}, number, cvv, nil
}

func generateCardNumber() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	cardNumber := "4"
	length := 16

	for len(cardNumber) < length-1 {
		cardNumber += strconv.Itoa(r.Intn(10))
	}

	cardNumber += luhnDigit(cardNumber + "0")
	return cardNumber
}

func luhnDigit(card string) string {
	sum := 0
	double := true

	for i := len(card) - 1; i >= 0; i-- {
		digit, _ := strconv.Atoi(string(card[i]))

		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		double = !double
	}

	luhnDigit := (10 - (sum % 10)) % 10
	return strconv.Itoa(luhnDigit)
}
