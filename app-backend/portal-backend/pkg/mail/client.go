package mail

import (
	"crypto/tls"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/smtp"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	TLSModeAuto     = "auto"
	TLSModeStartTLS = "starttls"
	TLSModeImplicit = "implicit"
	TLSModeNone     = "none"

	AuthModeRequired = "required"
	AuthModeOptional = "optional"
	AuthModeNone     = "none"
)

var errStartTLSNotSupported = errors.New("mail: smtp server does not support STARTTLS")

// Config holds SMTP connection details.
type Config struct {
	Host      string
	Port      int
	Username  string
	Password  string
	From      string
	TLSMode   string
	AuthMode  string
	HelloName string
}

// Client is a small SMTP helper.
type Client struct {
	cfg Config
}

// NewClient validates the configuration and returns a ready-to-use client.
func NewClient(cfg Config) (*Client, error) {
	cfg.Host, cfg.TLSMode = normalizeHostAndTLSMode(cfg.Host, cfg.TLSMode)
	cfg.AuthMode = normalizeAuthMode(cfg.AuthMode)

	if cfg.From == "" {
		cfg.From = cfg.Username
	}
	cfg.HelloName = normalizeHelloName(cfg.HelloName, cfg.From)

	if err := validate(cfg); err != nil {
		return nil, err
	}

	return &Client{cfg: cfg}, nil
}

// Send delivers a plain-text email to the provided recipients.
func (c *Client) Send(to []string, subject, body string) error {
	return c.SendRich(to, subject, body, "")
}

// SendRich delivers an email with explicit text/html alternatives.
func (c *Client) SendRich(to []string, subject, textBody, htmlBody string) error {
	recipients := normalizeRecipients(to)
	if len(recipients) == 0 {
		return errors.New("mail: no recipients provided")
	}

	msg := buildMessage(c.cfg.From, recipients, subject, textBody, htmlBody)

	switch c.cfg.TLSMode {
	case TLSModeNone:
		return c.sendMailPlain(recipients, msg)
	case TLSModeStartTLS:
		return c.sendMailStartTLS(recipients, msg, true)
	case TLSModeImplicit:
		return c.sendMailImplicitTLS(recipients, msg)
	case TLSModeAuto:
		if c.cfg.Port == 465 {
			return c.sendMailImplicitTLS(recipients, msg)
		}
		if err := c.sendMailStartTLS(recipients, msg, true); err != nil {
			if errors.Is(err, errStartTLSNotSupported) {
				return c.sendMailPlain(recipients, msg)
			}
			return err
		}
		return nil
	default:
		return fmt.Errorf("mail: unsupported tls mode %q", c.cfg.TLSMode)
	}
}

func validate(cfg Config) error {
	switch {
	case cfg.Host == "":
		return errors.New("mail: host is required")
	case cfg.Port <= 0:
		return errors.New("mail: port must be positive")
	case cfg.From == "":
		return errors.New("mail: from address is required")
	case cfg.TLSMode != TLSModeAuto && cfg.TLSMode != TLSModeStartTLS && cfg.TLSMode != TLSModeImplicit && cfg.TLSMode != TLSModeNone:
		return fmt.Errorf("mail: unsupported tls mode %q", cfg.TLSMode)
	case cfg.AuthMode != AuthModeRequired && cfg.AuthMode != AuthModeOptional && cfg.AuthMode != AuthModeNone:
		return fmt.Errorf("mail: unsupported auth mode %q", cfg.AuthMode)
	case cfg.AuthMode == AuthModeRequired && strings.TrimSpace(cfg.Username) == "":
		return errors.New("mail: username is required")
	case cfg.AuthMode == AuthModeRequired && strings.TrimSpace(cfg.Password) == "":
		return errors.New("mail: password is required")
	default:
		return nil
	}
}

func normalizeHostAndTLSMode(host, tlsMode string) (string, string) {
	host = strings.TrimSpace(host)
	mode := normalizeTLSMode(tlsMode)

	if strings.Contains(host, "://") {
		parsed, err := url.Parse(host)
		if err == nil {
			if hostname := strings.TrimSpace(parsed.Hostname()); hostname != "" {
				host = hostname
			}
			if mode == TLSModeAuto {
				switch strings.ToLower(strings.TrimSpace(parsed.Scheme)) {
				case "smtps":
					mode = TLSModeImplicit
				case "smtp":
					mode = TLSModeStartTLS
				}
			}
		}
	}

	// Accept accidental host:port values in SMTP_SERVER; SMTP_PORT remains the source of truth.
	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		host = parsedHost
	}

	return host, mode
}

func normalizeTLSMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", TLSModeAuto:
		return TLSModeAuto
	case TLSModeStartTLS:
		return TLSModeStartTLS
	case TLSModeImplicit, "tls", "ssl", "smtps":
		return TLSModeImplicit
	case TLSModeNone:
		return TLSModeNone
	default:
		return strings.ToLower(strings.TrimSpace(mode))
	}
}

func normalizeAuthMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", AuthModeRequired:
		return AuthModeRequired
	case AuthModeOptional, "auto":
		return AuthModeOptional
	case AuthModeNone, "disabled", "off", "false", "noauth", "no-auth":
		return AuthModeNone
	default:
		return strings.ToLower(strings.TrimSpace(mode))
	}
}

func normalizeHelloName(helloName, from string) string {
	name := strings.TrimSpace(helloName)
	if name != "" {
		return name
	}

	from = strings.TrimSpace(from)
	if at := strings.LastIndex(from, "@"); at > 0 && at+1 < len(from) {
		domain := strings.TrimSpace(from[at+1:])
		if domain != "" {
			return domain
		}
	}

	return "localhost.localdomain"
}

func normalizeRecipients(to []string) []string {
	recipients := make([]string, 0, len(to))
	for _, recipient := range to {
		trimmed := strings.TrimSpace(recipient)
		if trimmed == "" {
			continue
		}
		recipients = append(recipients, trimmed)
	}
	return recipients
}

func (c *Client) sendMailPlain(to []string, msg string) error {
	addr := net.JoinHostPort(c.cfg.Host, strconv.Itoa(c.cfg.Port))
	auth, err := c.smtpAuth()
	if err != nil {
		return err
	}
	if err := smtp.SendMail(addr, auth, c.cfg.From, to, []byte(msg)); err != nil {
		return fmt.Errorf("mail: smtp send (plain) failed (host=%s port=%d mode=%s authMode=%s): %w", c.cfg.Host, c.cfg.Port, c.cfg.TLSMode, c.cfg.AuthMode, err)
	}
	return nil
}

func (c *Client) sendMailStartTLS(to []string, msg string, requireTLS bool) error {
	addr := net.JoinHostPort(c.cfg.Host, strconv.Itoa(c.cfg.Port))
	client, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("mail: smtp dial failed (host=%s port=%d mode=%s): %w", c.cfg.Host, c.cfg.Port, c.cfg.TLSMode, err)
	}
	defer client.Close()

	if err := c.hello(client); err != nil {
		return err
	}

	ok, _ := client.Extension("STARTTLS")
	if !ok {
		if requireTLS {
			// Some deployments set starttls while using port 465 (implicit TLS endpoint).
			// Fallback keeps Gmail-style 465 configs working without disabling TLS.
			if c.cfg.Port == 465 {
				return c.sendMailImplicitTLS(to, msg)
			}
			return fmt.Errorf("%w (host=%s port=%d mode=%s)", errStartTLSNotSupported, c.cfg.Host, c.cfg.Port, c.cfg.TLSMode)
		}
	} else {
		if err := client.StartTLS(&tls.Config{ServerName: c.cfg.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("mail: smtp STARTTLS failed (host=%s port=%d): %w", c.cfg.Host, c.cfg.Port, err)
		}
	}

	if err := c.authenticateClient(client); err != nil {
		return err
	}

	return c.sendWithClient(client, to, msg)
}

func (c *Client) sendMailImplicitTLS(to []string, msg string) error {
	addr := net.JoinHostPort(c.cfg.Host, strconv.Itoa(c.cfg.Port))
	conn, err := tls.Dial("tcp", addr, &tls.Config{
		ServerName: c.cfg.Host,
		MinVersion: tls.VersionTLS12,
	})
	if err != nil {
		return fmt.Errorf("mail: smtp tls dial failed (host=%s port=%d): %w", c.cfg.Host, c.cfg.Port, err)
	}

	client, err := smtp.NewClient(conn, c.cfg.Host)
	if err != nil {
		conn.Close()
		return fmt.Errorf("mail: smtp client init failed (host=%s port=%d): %w", c.cfg.Host, c.cfg.Port, err)
	}
	defer client.Close()

	if err := c.hello(client); err != nil {
		return err
	}

	if err := c.authenticateClient(client); err != nil {
		return err
	}

	return c.sendWithClient(client, to, msg)
}

func (c *Client) smtpAuth() (smtp.Auth, error) {
	switch c.cfg.AuthMode {
	case AuthModeNone:
		return nil, nil
	case AuthModeOptional:
		if strings.TrimSpace(c.cfg.Username) == "" || strings.TrimSpace(c.cfg.Password) == "" {
			return nil, nil
		}
		return smtp.PlainAuth("", c.cfg.Username, c.cfg.Password, c.cfg.Host), nil
	case AuthModeRequired:
		if strings.TrimSpace(c.cfg.Username) == "" || strings.TrimSpace(c.cfg.Password) == "" {
			return nil, fmt.Errorf("mail: username and password are required for auth mode %q", c.cfg.AuthMode)
		}
		return smtp.PlainAuth("", c.cfg.Username, c.cfg.Password, c.cfg.Host), nil
	default:
		return nil, fmt.Errorf("mail: unsupported auth mode %q", c.cfg.AuthMode)
	}
}

func (c *Client) authenticateClient(client *smtp.Client) error {
	auth, err := c.smtpAuth()
	if err != nil {
		return err
	}
	if auth == nil {
		return nil
	}

	if err := client.Auth(auth); err != nil {
		if c.cfg.AuthMode == AuthModeOptional && isOptionalAuthBypassError(err) {
			return nil
		}
		return fmt.Errorf("mail: smtp auth failed (host=%s port=%d mode=%s authMode=%s): %w", c.cfg.Host, c.cfg.Port, c.cfg.TLSMode, c.cfg.AuthMode, err)
	}

	return nil
}

func isOptionalAuthBypassError(err error) bool {
	if errors.Is(err, io.EOF) {
		return true
	}
	msg := strings.ToLower(strings.TrimSpace(err.Error()))
	return strings.Contains(msg, "server doesn't support auth") ||
		strings.Contains(msg, "auth extension not supported") ||
		strings.Contains(msg, "authentication not enabled") ||
		strings.Contains(msg, "not implemented")
}

func (c *Client) hello(client *smtp.Client) error {
	if err := client.Hello(c.cfg.HelloName); err != nil {
		return fmt.Errorf("mail: smtp EHLO/HELO failed (hello=%s host=%s port=%d): %w", c.cfg.HelloName, c.cfg.Host, c.cfg.Port, err)
	}
	return nil
}

func (c *Client) sendWithClient(client *smtp.Client, to []string, msg string) error {
	if err := client.Mail(c.cfg.From); err != nil {
		return fmt.Errorf("mail: smtp MAIL FROM failed (from=%s): %w", c.cfg.From, err)
	}

	for _, recipient := range to {
		if err := client.Rcpt(recipient); err != nil {
			return fmt.Errorf("mail: smtp RCPT TO failed (to=%s): %w", recipient, err)
		}
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("mail: smtp DATA open failed: %w", err)
	}
	if _, err := writer.Write([]byte(msg)); err != nil {
		_ = writer.Close()
		return fmt.Errorf("mail: smtp DATA write failed: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("mail: smtp DATA close failed: %w", err)
	}

	if err := client.Quit(); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return fmt.Errorf("mail: smtp QUIT failed: %w", err)
	}
	return nil
}

func buildMessage(from string, to []string, subject, textBody, htmlBody string) string {
	boundary := fmt.Sprintf("apadcode-boundary-%d", time.Now().UnixNano())
	plainBody := normalizeLineEndings(strings.TrimSpace(textBody))
	if plainBody == "" {
		plainBody = normalizeLineEndings(strings.TrimSpace(subject))
	}
	htmlAlternative := strings.TrimSpace(htmlBody)
	if htmlAlternative == "" {
		htmlAlternative = renderHTMLBody(plainBody)
	}

	headers := []string{
		fmt.Sprintf("From: %s", from),
		fmt.Sprintf("To: %s", strings.Join(to, ",")),
		fmt.Sprintf("Subject: %s", subject),
		"MIME-Version: 1.0",
		fmt.Sprintf("Content-Type: multipart/alternative; boundary=%q", boundary),
		"",
	}

	builder := strings.Builder{}
	builder.WriteString(strings.Join(headers, "\r\n"))
	builder.WriteString("\r\n")
	builder.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	builder.WriteString("Content-Type: text/plain; charset=\"UTF-8\"\r\n")
	builder.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
	builder.WriteString(plainBody)
	if !strings.HasSuffix(plainBody, "\r\n") {
		builder.WriteString("\r\n")
	}

	builder.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	builder.WriteString("Content-Type: text/html; charset=\"UTF-8\"\r\n")
	builder.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
	builder.WriteString(htmlAlternative)
	if !strings.HasSuffix(htmlAlternative, "\r\n") {
		builder.WriteString("\r\n")
	}
	builder.WriteString(fmt.Sprintf("--%s--", boundary))

	return builder.String()
}

func normalizeLineEndings(body string) string {
	withLF := strings.ReplaceAll(body, "\r\n", "\n")
	withLF = strings.ReplaceAll(withLF, "\r", "\n")
	return strings.ReplaceAll(withLF, "\n", "\r\n")
}

func renderHTMLBody(body string) string {
	withLF := strings.ReplaceAll(body, "\r\n", "\n")
	withLF = strings.ReplaceAll(withLF, "\r", "\n")
	escaped := html.EscapeString(withLF)
	escaped = strings.ReplaceAll(escaped, "\n", "<br>\n")
	return "<html><body>" + escaped + "</body></html>"
}
