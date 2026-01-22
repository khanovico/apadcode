package mail

import (
	"errors"
	"fmt"
	"net/smtp"
	"strings"
)

// Config holds SMTP connection details.
type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

// Client is a small SMTP helper.
type Client struct {
	cfg Config
}

// NewClient validates the configuration and returns a ready-to-use client.
func NewClient(cfg Config) (*Client, error) {
	if cfg.From == "" {
		cfg.From = cfg.Username
	}

	if err := validate(cfg); err != nil {
		return nil, err
	}

	return &Client{cfg: cfg}, nil
}

// Send delivers a plain-text email to the provided recipients.
func (c *Client) Send(to []string, subject, body string) error {
	if len(to) == 0 {
		return errors.New("mail: no recipients provided")
	}

	addr := fmt.Sprintf("%s:%d", c.cfg.Host, c.cfg.Port)
	auth := smtp.PlainAuth("", c.cfg.Username, c.cfg.Password, c.cfg.Host)

	msg := buildMessage(c.cfg.From, to, subject, body)

	return smtp.SendMail(addr, auth, c.cfg.From, to, []byte(msg))
}

func validate(cfg Config) error {
	switch {
	case cfg.Host == "":
		return errors.New("mail: host is required")
	case cfg.Port <= 0:
		return errors.New("mail: port must be positive")
	case cfg.Username == "":
		return errors.New("mail: username is required")
	case cfg.Password == "":
		return errors.New("mail: password is required")
	case cfg.From == "":
		return errors.New("mail: from address is required")
	default:
		return nil
	}
}

func buildMessage(from string, to []string, subject, body string) string {
	headers := []string{
		fmt.Sprintf("From: %s", from),
		fmt.Sprintf("To: %s", strings.Join(to, ",")),
		fmt.Sprintf("Subject: %s", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=\"UTF-8\"",
		"",
	}
	return strings.Join(headers, "\r\n") + body
}
