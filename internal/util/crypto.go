package util

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"strconv"
)

var gcm cipher.AEAD

func InitEncryption(key string) error {
	if len(key) != 32 {
		return errors.New("ключ шифрования должен быть 32 байта")
	}

	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return err
	}

	gcm, err = cipher.NewGCM(block)
	if err != nil {
		return err
	}

	return nil
}

// имитация PGP
func EncryptPGP(plaintext string) (string, error) {
	if gcm == nil {
		return "", errors.New("шифрование не инициализировано")
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// имитация PGP
func DecryptPGP(encrypted []byte) (string, error) {
	if gcm == nil {
		return "", errors.New("шифрование не инициализировано")
	}

	data, err := base64.StdEncoding.DecodeString(string(encrypted))
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("неверный формат зашифрованных данных")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

func IsValidLuhn(cardNumber string) bool {
	if len(cardNumber) < 2 {
		return false
	}

	sum := 0
	double := false

	for i := len(cardNumber) - 1; i >= 0; i-- {
		digit, err := strconv.Atoi(string(cardNumber[i]))
		if err != nil {
			return false
		}

		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		double = !double
	}

	return sum%10 == 0
}

func CreateHMAC(data, secretKey string) string {
	secret := []byte(secretKey)
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

func VerifyHMAC(data, hmacValue, secretKey string) bool {
	expectedHMAC := CreateHMAC(data, secretKey)
	return hmac.Equal([]byte(expectedHMAC), []byte(hmacValue))
}
