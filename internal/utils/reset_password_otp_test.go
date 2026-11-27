package utils

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

const (
	testEmail  = "user@example.com"
	testOTPKey = "otp:reset-password:" + testEmail
)

func newTestRedis(t *testing.T) (*miniredis.Miniredis, *redis.Client) {
	t.Helper()
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	return server, client
}

func storeResetOTP(t *testing.T, client *redis.Client, otp string) {
	t.Helper()
	if err := client.Set(context.Background(), testOTPKey, otp, otpTTL).Err(); err != nil {
		t.Fatalf("store OTP: %v", err)
	}
}

func guessWrong(t *testing.T, client *redis.Client, times int) {
	t.Helper()
	for range times {
		err := VerifyResetPasswordOTP(context.Background(), client, testEmail, "000000")
		if err == nil {
			t.Fatal("wrong OTP was accepted")
		}
	}
}

func TestResetOTPBlocksCorrectCodeAfterFiveWrongGuesses(t *testing.T) {
	_, client := newTestRedis(t)
	storeResetOTP(t, client, "123456")
	guessWrong(t, client, 5)

	err := VerifyResetPasswordOTP(context.Background(), client, testEmail, "123456")
	if !errors.Is(err, ErrOTPRateLimited) {
		t.Fatalf("error = %v, want ErrOTPRateLimited", err)
	}
}

func TestResetOTPNewCodeDoesNotResetAttempts(t *testing.T) {
	_, client := newTestRedis(t)
	storeResetOTP(t, client, "123456")
	guessWrong(t, client, 5)
	storeResetOTP(t, client, "654321")

	err := VerifyResetPasswordOTP(context.Background(), client, testEmail, "654321")
	if !errors.Is(err, ErrOTPRateLimited) {
		t.Fatalf("error = %v, want ErrOTPRateLimited", err)
	}
}

func TestResetOTPAcceptsFifthAttemptOnceAndClearsAttempts(t *testing.T) {
	_, client := newTestRedis(t)
	ctx := context.Background()
	storeResetOTP(t, client, "123456")
	guessWrong(t, client, 4)

	if err := VerifyResetPasswordOTP(ctx, client, testEmail, "123456"); err != nil {
		t.Fatalf("correct OTP rejected: %v", err)
	}
	if err := VerifyResetPasswordOTP(ctx, client, testEmail, "123456"); err == nil {
		t.Fatal("OTP was accepted twice")
	}

	storeResetOTP(t, client, "654321")
	guessWrong(t, client, 3)
	if err := VerifyResetPasswordOTP(ctx, client, testEmail, "654321"); err != nil {
		t.Fatalf("attempts were not cleared after success: %v", err)
	}
}

func TestResetOTPParallelGuessesCannotExceedLimit(t *testing.T) {
	_, client := newTestRedis(t)
	storeResetOTP(t, client, "123456")

	var (
		wg        sync.WaitGroup
		mu        sync.Mutex
		evaluated int
	)
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := VerifyResetPasswordOTP(context.Background(), client, testEmail, "000000")
			if !errors.Is(err, ErrOTPRateLimited) {
				mu.Lock()
				evaluated++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if evaluated != 5 {
		t.Fatalf("evaluated guesses = %d, want 5", evaluated)
	}
}

func TestResetOTPAttemptsExpireAfterWindow(t *testing.T) {
	server, client := newTestRedis(t)
	storeResetOTP(t, client, "123456")
	guessWrong(t, client, 5)

	server.FastForward(time.Hour + time.Second)
	storeResetOTP(t, client, "654321")

	if err := VerifyResetPasswordOTP(context.Background(), client, testEmail, "654321"); err != nil {
		t.Fatalf("correct OTP rejected after window: %v", err)
	}
}

func TestResetOTPSendIsLimitedPerEmail(t *testing.T) {
	server, client := newTestRedis(t)
	ctx := context.Background()

	// SMTP is not configured in tests, so permitted sends fail at delivery.
	for attempt := 1; attempt <= 3; attempt++ {
		_, err := SendResetPasswordOTP(ctx, client, testEmail)
		if errors.Is(err, ErrOTPRateLimited) {
			t.Fatalf("send %d was rate limited too early", attempt)
		}
	}

	// Different casing and spacing must count against the same account.
	_, err := SendResetPasswordOTP(ctx, client, " User@Example.com ")
	if !errors.Is(err, ErrOTPRateLimited) {
		t.Fatalf("fourth send error = %v, want ErrOTPRateLimited", err)
	}

	server.FastForward(15*time.Minute + time.Second)
	if _, err := SendResetPasswordOTP(ctx, client, testEmail); errors.Is(err, ErrOTPRateLimited) {
		t.Fatal("send still limited after window")
	}
}
