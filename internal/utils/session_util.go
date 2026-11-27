package utils

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const revokedUserPrefix = "revoked-user:"

// RevokeUserSessions rejects every token issued to the user up to now.
func RevokeUserSessions(ctx context.Context, client *redis.Client, userID string) error {
	if client == nil {
		return errors.New("redis client is not initialized")
	}
	// Kept as long as the longest-lived token.
	if err := client.Set(ctx, revokedUserPrefix+userID, time.Now().Unix(), refreshTokenLifetime).Err(); err != nil {
		return fmt.Errorf("revoke sessions: %w", err)
	}
	return nil
}

// IsSessionRevoked reports whether a token issued at issuedAt has been revoked.
func IsSessionRevoked(ctx context.Context, client *redis.Client, userID string, issuedAt time.Time) (bool, error) {
	revokedAt, err := client.Get(ctx, revokedUserPrefix+userID).Int64()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read revoked sessions: %w", err)
	}
	return issuedAt.Unix() <= revokedAt, nil
}
