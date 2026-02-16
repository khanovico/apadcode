package mail

import (
	"fmt"
	"os"
	"strconv"
)

// NoReplyMailer wraps the mail client for no-reply sender flows.
type NoReplyMailer struct {
	client *Client
}

// NewNoReplyMailerFromEnv builds a no-reply mailer using SMTP env vars.
func NewNoReplyMailerFromEnv() (*NoReplyMailer, error) {
	host := os.Getenv("SMTP_SERVER")
	portStr := os.Getenv("SMTP_PORT")
	tlsMode := os.Getenv("SMTP_TLS_MODE")
	authMode := os.Getenv("SMTP_AUTH_MODE")
	helloName := os.Getenv("SMTP_HELO_NAME")
	username := os.Getenv("EMAIL_SENDER")
	password := os.Getenv("EMAIL_PWD")

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("invalid SMTP_PORT: %w", err)
	}

	client, err := NewClient(Config{
		Host:      host,
		Port:      port,
		Username:  username,
		Password:  password,
		From:      username,
		TLSMode:   tlsMode,
		AuthMode:  authMode,
		HelloName: helloName,
	})
	if err != nil {
		return nil, err
	}

	return &NoReplyMailer{client: client}, nil
}

// Send delegates to the underlying mail client.
func (m *NoReplyMailer) Send(to []string, subject, body string) error {
	return m.client.Send(to, subject, body)
}

// SendRich delegates to the underlying mail client with text/html alternatives.
func (m *NoReplyMailer) SendRich(to []string, subject, textBody, htmlBody string) error {
	return m.client.SendRich(to, subject, textBody, htmlBody)
}
