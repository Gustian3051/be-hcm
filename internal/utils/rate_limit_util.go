package utils

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrOTPRateLimited is returned for every exceeded authentication limit.
var ErrOTPRateLimited = errors.New("too many attempts, try again later")

// INCR and EXPIRE run in one script so a counter can never be left without TTL.
var countInWindowScript = redis.NewScript(`
local count = redis.call("INCR", KEYS[1])
if count == 1 then
	redis.call("PEXPIRE", KEYS[1], ARGV[1])
end
return count
`)

// ConsumeLimit atomically counts one use of key and fails once limit is exceeded
// within window.
func ConsumeLimit(ctx context.Context, client *redis.Client, key string, limit int, window time.Duration) error {
	if client == nil {
		return errors.New("redis client is not initialized")
	}
	count, err := countInWindowScript.Run(ctx, client, []string{key}, window.Milliseconds()).Int()
	if err != nil {
		return fmt.Errorf("count rate limit: %w", err)
	}
	if count > limit {
		return ErrOTPRateLimited
	}
	return nil
}
