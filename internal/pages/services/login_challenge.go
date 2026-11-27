package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// A login challenge is created only after the password (or Firebase token) has
// been checked. The OTP endpoints accept the challenge ID, never a user ID.
const (
	loginChallengePrefix = "login-challenge:"
	loginChallengeTTL    = 15 * time.Minute

	maxPasswordAttempts   = 10
	passwordAttemptWindow = 15 * time.Minute
	maxLoginOTPSends      = 5
	loginOTPSendWindow    = 15 * time.Minute
	maxLoginOTPAttempts   = 5
	loginOTPAttemptWindow = time.Hour
)

func passwordAttemptKey(email string) string { return "login:attempts:" + email }
func otpSendKey(userID string) string        { return "otp:login:sends:" + userID }
func otpAttemptKey(userID string) string     { return "otp:login:attempts:" + userID }

// sendLoginOTP mails a new code, within the per-account send limit.
func (s *AuthService) sendLoginOTP(ctx context.Context, user *models.User) error {
	if err := utils.ConsumeLimit(ctx, s.RedisClient, otpSendKey(user.ID.String()), maxLoginOTPSends, loginOTPSendWindow); err != nil {
		return err
	}
	otp, err := utils.SendOTPToEmail(user.Email)
	if err != nil {
		return fmt.Errorf("failed send otp: %w", err)
	}
	if err := utils.SaveOTPToRedis(ctx, s.RedisClient, user.ID, otp); err != nil {
		return fmt.Errorf("failed save otp redis: %w", err)
	}
	return nil
}

func (s *AuthService) startLoginChallenge(ctx context.Context, user *models.User) (uuid.UUID, error) {
	if err := s.sendLoginOTP(ctx, user); err != nil {
		return uuid.Nil, err
	}
	challengeID := uuid.New()
	if err := s.RedisClient.Set(ctx, loginChallengePrefix+challengeID.String(), user.ID.String(), loginChallengeTTL).Err(); err != nil {
		return uuid.Nil, fmt.Errorf("store login challenge: %w", err)
	}
	return challengeID, nil
}

func (s *AuthService) challengeUserID(ctx context.Context, challengeID uuid.UUID) (uuid.UUID, error) {
	if s.RedisClient == nil {
		return uuid.Nil, errors.New("redis client is not initialized")
	}
	value, err := s.RedisClient.Get(ctx, loginChallengePrefix+challengeID.String()).Result()
	if errors.Is(err, redis.Nil) {
		return uuid.Nil, ErrInvalidLoginChallenge
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("read login challenge: %w", err)
	}
	userID, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, fmt.Errorf("parse login challenge: %w", err)
	}
	return userID, nil
}
