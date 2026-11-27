package services

import (
	"context"
	"errors"
	"testing"

	"humadify/config"
	"humadify/internal/dto"
	"humadify/internal/utils"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const resetEmail = "user@example.com"

func newForgotPasswordFixture(t *testing.T) (*ForgotPasswordService, *redis.Client, uuid.UUID) {
	t.Helper()
	useFakeSMTP(t)
	previousKey := config.Cfg.JWTSecretBytes
	config.Cfg.JWTSecretBytes = []byte("0123456789abcdef0123456789abcdef")
	t.Cleanup(func() { config.Cfg.JWTSecretBytes = previousKey })
	db := newTestDB(t,
		"CREATE TABLE users (id text, email text, company_profile_id text)",
		"CREATE TABLE employees (id text, user_id text, full_name text)",
		"CREATE TABLE log_actions (id text, user_id text, company_profile_id text, action text, ip_address text, date_time datetime)",
	)
	userID := uuid.New()
	if err := db.Exec("INSERT INTO users (id, email) VALUES (?, ?)", userID.String(), resetEmail).Error; err != nil {
		t.Fatalf("insert user: %v", err)
	}

	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	return NewForgotPasswordService(db, client), client, userID
}

func requestReset(t *testing.T, service *ForgotPasswordService) uuid.UUID {
	t.Helper()
	response, err := service.RequestForgotPassword(context.Background(), dto.ForgotPasswordRequest{Email: resetEmail}, "127.0.0.1")
	if err != nil {
		t.Fatalf("request reset: %v", err)
	}
	return response.UserID
}

func TestForgotPasswordDoesNotExposeUserID(t *testing.T) {
	service, client, userID := newForgotPasswordFixture(t)
	ctx := context.Background()

	sessionID := requestReset(t, service)
	if sessionID == userID {
		t.Fatal("response exposes the real user ID")
	}

	// The real user ID must not drive the reset flow.
	otp := client.Get(ctx, "otp:reset-password:"+resetEmail).Val()
	if _, err := service.VerifyOTPPassword(ctx, dto.VerifyOTPRequest{OTP: otp}, userID, "127.0.0.1"); !errors.Is(err, ErrInvalidOTP) {
		t.Fatalf("verify with user ID error = %v, want ErrInvalidOTP", err)
	}
	if _, err := service.ResendOTPPassword(ctx, userID, "127.0.0.1"); !errors.Is(err, ErrInvalidOTP) {
		t.Fatalf("resend with user ID error = %v, want ErrInvalidOTP", err)
	}
}

func TestForgotPasswordSessionCompletesFlow(t *testing.T) {
	service, client, userID := newForgotPasswordFixture(t)
	ctx := context.Background()
	sessionID := requestReset(t, service)

	if _, err := service.ResendOTPPassword(ctx, sessionID, "127.0.0.1"); err != nil {
		t.Fatalf("resend: %v", err)
	}
	otp := client.Get(ctx, "otp:reset-password:"+resetEmail).Val()
	response, err := service.VerifyOTPPassword(ctx, dto.VerifyOTPRequest{OTP: otp}, sessionID, "127.0.0.1")
	if err != nil {
		t.Fatalf("verify: %v", err)
	}

	claims, err := utils.ValidateResetPasswordToken(response.ResetToken)
	if err != nil {
		t.Fatalf("reset token: %v", err)
	}
	if claims.UserID != userID.String() {
		t.Fatalf("token user = %s, want %s", claims.UserID, userID)
	}
}

func TestVerifyOTPPasswordKeepsRateLimitError(t *testing.T) {
	service, _, _ := newForgotPasswordFixture(t)
	sessionID := requestReset(t, service)

	// A six-character code that can never equal a numeric OTP.
	request := dto.VerifyOTPRequest{OTP: "abcdef"}
	for range 5 {
		_, err := service.VerifyOTPPassword(context.Background(), request, sessionID, "127.0.0.1")
		if !errors.Is(err, ErrInvalidOTP) {
			t.Fatalf("error = %v, want ErrInvalidOTP", err)
		}
	}

	_, err := service.VerifyOTPPassword(context.Background(), request, sessionID, "127.0.0.1")
	if !errors.Is(err, utils.ErrOTPRateLimited) {
		t.Fatalf("sixth attempt error = %v, want ErrOTPRateLimited", err)
	}
}
