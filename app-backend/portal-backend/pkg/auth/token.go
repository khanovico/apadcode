package auth

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID          string               `json:"uid"`
	Perms           []string             `json:"perms,omitempty"`
	WorkspacePerms  []WorkspacePermClaim `json:"wps,omitempty"`
	jwt.RegisteredClaims
}

// WorkspacePermClaim encodes permissions for a workspace.
type WorkspacePermClaim struct {
	WorkspaceID string   `json:"wid"`
	Perms       []string `json:"perms"`
}

var (
	errMissingSecret = errors.New("PORTAL_JWT_SECRET is not set")
)

func secretKey() (string, error) {
	secret := os.Getenv("PORTAL_JWT_SECRET")
	if secret == "" {
		return "", errMissingSecret
	}
	return secret, nil
}

// GenerateToken issues a signed JWT bound to a user account.
func GenerateToken(userID string, perms []string, workspacePerms []WorkspacePermClaim, ttl time.Duration) (string, error) {
	secret, err := secretKey()
	if err != nil {
		return "", err
	}

	now := time.Now().UTC()
	claims := Claims{
		UserID:         userID,
		Perms:          perms,
		WorkspacePerms: workspacePerms,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseToken validates a JWT and returns its claims.
func ParseToken(tokenStr string) (*Claims, error) {
	secret, err := secretKey()
	if err != nil {
		return nil, err
	}

	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}

	return claims, nil
}
