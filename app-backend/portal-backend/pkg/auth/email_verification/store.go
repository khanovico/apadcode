package emailverification

import (
	"context"
	"errors"
	"time"

	redispkg "github.com/apadlab/portal-backend/pkg/redis"
)

func storeSignupCode(ctx context.Context, email, code string, ttl time.Duration) error {
	client := redispkg.GetClient()
	if client == nil {
		return errors.New("redis client not initialized")
	}

	key, err := signupCodeKey(email)
	if err != nil {
		return err
	}

	normalizedCode := normalizeCode(code)
	return client.Set(ctx, key, normalizedCode, ttl).Err()
}

func deleteSignupCode(ctx context.Context, email string) error {
	client := redispkg.GetClient()
	if client == nil {
		return errors.New("redis client not initialized")
	}

	key, err := signupCodeKey(email)
	if err != nil {
		return err
	}

	return client.Del(ctx, key).Err()
}

func verifyAndConsumeSignupCode(ctx context.Context, email, code string) (bool, error) {
	key, err := signupCodeKey(email)
	if err != nil {
		return false, err
	}

	normalizedCode := normalizeCode(code)
	return redispkg.CompareAndDelete(ctx, key, normalizedCode)
}
