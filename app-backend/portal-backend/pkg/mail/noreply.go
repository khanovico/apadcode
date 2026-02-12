package mail

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// NoReplyMailer wraps the mail client for no-reply sender flows.
type NoReplyMailer struct {
	client *Client
}

// NewNoReplyMailerFromEnv builds a no-reply mailer using SMTP env vars.
func NewNoReplyMailerFromEnv() (*NoReplyMailer, error) {
	host := os.Getenv("SMTP_SERVER")
	portStr := os.Getenv("SMTP_PORT")
	username := firstNonEmptyEnv("NO_REPLY_EMAIL_SENDER", "EMAIL_SENDER")
	password := firstNonEmptyEnv("NO_REPLY_EMAIL_PWD", "EMAIL_PWD")

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("invalid SMTP_PORT: %w", err)
	}

	client, err := NewClient(Config{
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

// Send delegates to the underlying mail client.
func (m *NoReplyMailer) Send(to []string, subject, body string) error {
	return m.client.Send(to, subject, body)
}

func firstNonEmptyEnv(keys ...string) string {
	for _, key := range keys {
		value := strings.TrimSpace(os.Getenv(key))
		if value != "" {
			return value
		}
	}
	return ""
}
