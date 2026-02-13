package emailverification

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/mail"
	"strings"

	redispkg "github.com/apadlab/portal-backend/pkg/redis"
)

const (
	publicWorkspaceNamespace = "public"
)

// NormalizeEmail normalizes an email for consistent lookups and keys.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// IsValidEmailAddress validates email syntax.
func IsValidEmailAddress(email string) bool {
	normalized := NormalizeEmail(email)
	if normalized == "" {
		return false
	}

	parsed, err := mail.ParseAddress(normalized)
	if err != nil {
		return false
	}

	return strings.EqualFold(parsed.Address, normalized)
}

func signupCodeKey(email string) (string, error) {
	normalized := NormalizeEmail(email)
	sum := sha256.Sum256([]byte(normalized))
	emailHash := hex.EncodeToString(sum[:])

	return redispkg.WorkspaceKey(publicWorkspaceNamespace, "auth", "signup", "verification", "email", emailHash)
}

func normalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func generateSignupCode(length int, alphabet string) (string, error) {
	if length <= 0 {
		return "", errors.New("verification code length must be positive")
	}
	if len(alphabet) == 0 {
		return "", errors.New("verification alphabet is empty")
	}

	randomBytes := make([]byte, length)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	code := make([]byte, length)
	alphabetBytes := []byte(alphabet)
	for i, value := range randomBytes {
		code[i] = alphabetBytes[int(value)%len(alphabetBytes)]
	}

	return string(code), nil
}
