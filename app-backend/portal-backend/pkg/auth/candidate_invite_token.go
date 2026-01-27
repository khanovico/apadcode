package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// CandidateInviteClaims represents a signed candidate invite session.
type CandidateInviteClaims struct {
	InviteID       string `json:"iid"`
	InviteCode     string `json:"icode"`
	WorkspaceID    string `json:"wid"`
	TestID         string `json:"tid"`
	CandidateEmail string `json:"email"`
	CandidateName  string `json:"name"`
	jwt.RegisteredClaims
}

// GenerateCandidateInviteToken issues a signed token bound to a candidate invite.
func GenerateCandidateInviteToken(
	inviteID string,
	inviteCode string,
	workspaceID string,
	testID string,
	candidateEmail string,
	candidateName string,
	ttl time.Duration,
) (string, error) {
	secret, err := secretKey()
	if err != nil {
		return "", err
	}

	now := time.Now().UTC()
	claims := CandidateInviteClaims{
		InviteID:       inviteID,
		InviteCode:     inviteCode,
		WorkspaceID:    workspaceID,
		TestID:         testID,
		CandidateEmail: candidateEmail,
		CandidateName:  candidateName,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseCandidateInviteToken validates the token and returns candidate invite claims.
func ParseCandidateInviteToken(tokenStr string) (*CandidateInviteClaims, error) {
	secret, err := secretKey()
	if err != nil {
		return nil, err
	}

	token, err := jwt.ParseWithClaims(tokenStr, &CandidateInviteClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*CandidateInviteClaims)
	if !ok || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return claims, nil
}
