package emailverification

import (
	"context"
	"fmt"
	"time"

	"github.com/apadlab/portal-backend/pkg/log4v"
	mailpkg "github.com/apadlab/portal-backend/pkg/mail"
)

type SignupCodeMetadata struct {
	CodeLength int
	CodeTTL    time.Duration
}

// SendSignupCode generates, stores, and emails a signup verification code.
func SendSignupCode(ctx context.Context, email string) (SignupCodeMetadata, error) {
	normalizedEmail := NormalizeEmail(email)
	policy, err := loadSignupPolicy()
	if err != nil {
		return SignupCodeMetadata{}, err
	}

	code, err := generateSignupCode(policy.CodeLength, policy.CodeAlphabet)
	if err != nil {
		return SignupCodeMetadata{}, err
	}

	if err := storeSignupCode(ctx, normalizedEmail, code, policy.CodeTTL); err != nil {
		return SignupCodeMetadata{}, err
	}

	if err := sendSignupCodeEmail(normalizedEmail, code, policy.CodeTTL); err != nil {
		if deleteErr := deleteSignupCode(ctx, normalizedEmail); deleteErr != nil {
			log4v.WithError(deleteErr).Warn("failed to cleanup signup verification code after send failure")
		}
		return SignupCodeMetadata{}, err
	}

	return SignupCodeMetadata{
		CodeLength: policy.CodeLength,
		CodeTTL:    policy.CodeTTL,
	}, nil
}

// VerifySignupCode validates and consumes a signup verification code.
func VerifySignupCode(ctx context.Context, email, code string) (bool, error) {
	policy, err := loadSignupPolicy()
	if err != nil {
		return false, err
	}

	normalizedCode := normalizeCode(code)
	if len(normalizedCode) != policy.CodeLength {
		return false, nil
	}

	normalizedEmail := NormalizeEmail(email)
	return verifyAndConsumeSignupCode(ctx, normalizedEmail, normalizedCode)
}

func sendSignupCodeEmail(email, code string, ttl time.Duration) error {
	mailer, err := mailpkg.NewNoReplyMailerFromEnv()
	if err != nil {
		return fmt.Errorf("prepare no-reply mailer: %w", err)
	}

	subject := "Your APAD signup verification code"
	body := fmt.Sprintf(
		"Your verification code is: %s\n\nThis code expires in %d minutes.",
		code,
		int(ttl/time.Minute),
	)

	return mailer.Send([]string{email}, subject, body)
}
