package emailverification

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultSignupCodeLength      = 6
	defaultSignupCodeTTLSeconds  = 3600
	defaultSignupCodeAlphabet    = "ABCDEFGHJKLMNPQRSTUVWXYZ"
	envSignupCodeLength          = "SIGNUP_EMAIL_VERIFICATION_CODE_LENGTH"
	envSignupCodeTTLSeconds      = "SIGNUP_EMAIL_VERIFICATION_TTL_SECONDS"
	envSignupCodeAlphabet        = "SIGNUP_EMAIL_VERIFICATION_ALPHABET"
	maxAllowedSignupCodeLength   = 32
	minAllowedSignupCodeAlphabet = 2
)

type SignupPolicy struct {
	CodeLength   int
	CodeTTL      time.Duration
	CodeAlphabet string
}

func loadSignupPolicy() (SignupPolicy, error) {
	codeLength, err := parsePositiveIntFromEnv(envSignupCodeLength, defaultSignupCodeLength)
	if err != nil {
		return SignupPolicy{}, err
	}
	if codeLength > maxAllowedSignupCodeLength {
		return SignupPolicy{}, fmt.Errorf("%s must be <= %d", envSignupCodeLength, maxAllowedSignupCodeLength)
	}

	ttlSeconds, err := parsePositiveIntFromEnv(envSignupCodeTTLSeconds, defaultSignupCodeTTLSeconds)
	if err != nil {
		return SignupPolicy{}, err
	}

	alphabet := normalizeAlphabet(os.Getenv(envSignupCodeAlphabet))
	if alphabet == "" {
		alphabet = defaultSignupCodeAlphabet
	}
	if len(alphabet) < minAllowedSignupCodeAlphabet {
		return SignupPolicy{}, fmt.Errorf("%s must include at least %d unique characters", envSignupCodeAlphabet, minAllowedSignupCodeAlphabet)
	}

	return SignupPolicy{
		CodeLength:   codeLength,
		CodeTTL:      time.Duration(ttlSeconds) * time.Second,
		CodeAlphabet: alphabet,
	}, nil
}

func parsePositiveIntFromEnv(key string, defaultValue int) (int, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return defaultValue, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", key)
	}

	return parsed, nil
}

func normalizeAlphabet(raw string) string {
	clean := strings.ToUpper(strings.TrimSpace(raw))
	if clean == "" {
		return ""
	}

	seen := make(map[rune]struct{}, len(clean))
	builder := strings.Builder{}
	for _, r := range clean {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			continue
		}
		if _, exists := seen[r]; exists {
			continue
		}
		seen[r] = struct{}{}
		builder.WriteRune(r)
	}

	return builder.String()
}
