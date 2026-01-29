package emailservice

import (
	"fmt"
	"os"
	"strconv"

	"github.com/apadlab/portal-backend/pkg/mail"
)

type NoReplyMailer struct {
	client *mail.Client
}

func NewNoReplyMailerFromEnv() (*NoReplyMailer, error) {
	host := os.Getenv("SMTP_SERVER")
	portStr := os.Getenv("SMTP_PORT")
	username := os.Getenv("EMAIL_SENDER")
	password := os.Getenv("EMAIL_PWD")

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("invalid SMTP_PORT: %w", err)
	}

	client, err := mail.NewClient(mail.Config{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
		From:     username,
	})
	if err != nil {
		return nil, err
	}

	return &NoReplyMailer{client: client}, nil
}

func (m *NoReplyMailer) Send(to []string, subject, body string) error {
	return m.client.Send(to, subject, body)
}
