package service

import (
	"bank_app/internal/logger"
	"crypto/tls"
	"fmt"
	"log"

	"github.com/go-mail/mail/v2"
	"github.com/sirupsen/logrus"
)

type NotificationService struct {
	smtpHost     string
	smtpPort     int
	smtpUser     string
	smtpPassword string
	log          *logrus.Entry
}

func NewNotificationService(smtpHost, smtpUser, smtpPassword string) *NotificationService {
	return &NotificationService{
		smtpHost:     smtpHost,
		smtpPort:     587,
		smtpUser:     smtpUser,
		smtpPassword: smtpPassword,
		log:          logger.GetLogger().WithField("service", "notification"),
	}
}

func (s *NotificationService) createMessage(to string, subject string, body string) *mail.Message {
	m := mail.NewMessage()
	m.SetHeader("From", s.smtpUser)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)
	return m
}

func (s *NotificationService) createDialer() *mail.Dialer {
	d := mail.NewDialer(s.smtpHost, s.smtpPort, s.smtpUser, s.smtpPassword)
	d.TLSConfig = &tls.Config{
		ServerName:         s.smtpHost,
		InsecureSkipVerify: false,
	}
	return d
}

func sendEmail(d *mail.Dialer, m *mail.Message) error {
	if err := d.DialAndSend(m); err != nil {
		log.Printf("SMTP error: %v", err)
		return fmt.Errorf("email sending failed")
	}
	return nil
}

func (s *NotificationService) SendPaymentEmail(userEmail, message string, amount float64) error {
	content := fmt.Sprintf(`
        <h1>Состояние оплаты</h1>
        <p>%s</p>
        <p>Сумма: <strong>%.2f RUB</strong></p>
        <small>Это автоматическое уведомление</small>
    `, message, amount)
	m := s.createMessage(userEmail, "Проведение оплаты кредита", content)
	d := s.createDialer()
	if err := sendEmail(d, m); err != nil {
		return err
	}
	log.Printf("Email sent to %s", userEmail)
	return nil
}
