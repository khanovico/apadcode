package redis

import (
	"context"
	"errors"

	goredis "github.com/redis/go-redis/v9"
)

const compareAndDeleteRetryLimit = 3

// CompareAndDelete atomically deletes a key only when its value matches expectedValue.
func CompareAndDelete(ctx context.Context, key, expectedValue string) (bool, error) {
	if client == nil {
		return false, errors.New("redis client not initialized")
	}

	for attempt := 0; attempt < compareAndDeleteRetryLimit; attempt++ {
		var deleted bool

		err := client.Watch(ctx, func(tx *goredis.Tx) error {
			currentValue, getErr := tx.Get(ctx, key).Result()
			if errors.Is(getErr, goredis.Nil) {
				return nil
			}
			if getErr != nil {
				return getErr
			}
			if currentValue != expectedValue {
				return nil
			}

			_, pipeErr := tx.TxPipelined(ctx, func(pipe goredis.Pipeliner) error {
				pipe.Del(ctx, key)
				return nil
			})
			if pipeErr != nil {
				return pipeErr
			}

			deleted = true
			return nil
		}, key)

		if errors.Is(err, goredis.TxFailedErr) {
			continue
		}
		if err != nil {
			return false, err
		}

		return deleted, nil
	}

	return false, nil
}
