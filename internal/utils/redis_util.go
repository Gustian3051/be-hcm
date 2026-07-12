package utils

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const authenticationOTPTTL = 10 * time.Minute

type OTPData struct {
	Code     string
	Attempts int
}

func SaveOTPToRedis(ctx context.Context, client *redis.Client, userID uuid.UUID, otp string) error {
	if client == nil {
		return errors.New("redis client is not initialized")
	}

	key := "otp:" + userID.String()
	pipeline := client.TxPipeline()
	pipeline.HSet(ctx, key, map[string]interface{}{
		"code":     otp,
		"attempts": 0,
	})
	pipeline.Expire(ctx, key, authenticationOTPTTL)
	if _, err := pipeline.Exec(ctx); err != nil {
		return fmt.Errorf("save OTP: %w", err)
	}
	return nil
}

func GetOTP(ctx context.Context, client *redis.Client, userID string) (*OTPData, error) {
	if client == nil {
		return nil, errors.New("redis client is not initialized")
	}

	data, err := client.HGetAll(ctx, "otp:"+userID).Result()
	if err != nil {
		return nil, fmt.Errorf("read OTP: %w", err)
	}
	if len(data) == 0 {
		return nil, errors.New("otp not found or expired")
	}

	attempts, err := strconv.Atoi(data["attempts"])
	if err != nil {
		return nil, fmt.Errorf("parse OTP attempts: %w", err)
	}
	if data["code"] == "" {
		return nil, errors.New("invalid OTP data")
	}

	return &OTPData{Code: data["code"], Attempts: attempts}, nil
}

func IncrementOTPAttempts(ctx context.Context, client *redis.Client, userID string) error {
	if client == nil {
		return errors.New("redis client is not initialized")
	}
	if err := client.HIncrBy(ctx, "otp:"+userID, "attempts", 1).Err(); err != nil {
		return fmt.Errorf("increment OTP attempts: %w", err)
	}
	return nil
}

func DeleteOTP(ctx context.Context, client *redis.Client, userID string) error {
	if client == nil {
		return errors.New("redis client is not initialized")
	}
	if err := client.Del(ctx, "otp:"+userID).Err(); err != nil {
		return fmt.Errorf("delete OTP: %w", err)
	}
	return nil
}
