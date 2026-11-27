package services

import (
	"errors"
	"testing"

	"humadify/config"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	loginEmail    = "user@example.com"
	loginPassword = "correct-password"
)

type loginFixture struct {
	service AuthServiceInterface
	redis   *redis.Client
	userID  uuid.UUID
}

func newLoginFixture(t *testing.T) loginFixture {
	t.Helper()
	t.Chdir("../../..") // the OTP e-mail template is relative to the repository root
	useFakeSMTP(t)
	previousKey := config.Cfg.JWTSecretBytes
	config.Cfg.JWTSecretBytes = []byte("0123456789abcdef0123456789abcdef")
	t.Cleanup(func() { config.Cfg.JWTSecretBytes = previousKey })

	db := newTestDB(t)
	createModelTables(t, db, &models.User{}, &models.Employee{}, &models.Role{}, &models.Shift{}, &models.LogAction{})
	hash, err := utils.HashPassword(loginPassword)
	must(t, err)
	userID := uuid.New()
	must(t, db.Omit("Employees").Create(&models.User{ID: userID, Email: loginEmail, Password: hash}).Error)

	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	service := NewAuthService(NewRoleAndPermissionService(db, nil), NewCompanyProfileService(db, nil), client, nil, db)
	return loginFixture{service: service, redis: client, userID: userID}
}

func (f loginFixture) login(t *testing.T, password string) (*dto.AuthResponse, error) {
	t.Helper()
	return f.service.LoginManual(dto.LoginRequest{Email: loginEmail, Password: password}, "ip")
}

func (f loginFixture) challenge(t *testing.T) uuid.UUID {
	t.Helper()
	response, err := f.login(t, loginPassword)
	must(t, err)
	return uuid.MustParse(response.UserInfo.ID)
}

func (f loginFixture) otp(t *testing.T) string {
	return f.redis.HGet(t.Context(), "otp:"+f.userID.String(), "code").Val()
}

func TestLoginOTPRequiresChallengeFromPassword(t *testing.T) {
	f := newLoginFixture(t)

	challengeID := f.challenge(t)
	if challengeID == f.userID {
		t.Fatal("pre-OTP response exposes the real user ID")
	}

	if _, err := f.service.ResendOTP(f.userID, "ip"); !errors.Is(err, ErrInvalidLoginChallenge) {
		t.Fatalf("resend with user ID error = %v, want ErrInvalidLoginChallenge", err)
	}
	if _, err := f.service.VerifyOTP(f.userID, f.otp(t), "ip"); !errors.Is(err, ErrInvalidLoginChallenge) {
		t.Fatalf("verify with user ID error = %v, want ErrInvalidLoginChallenge", err)
	}

	response, err := f.service.VerifyOTP(challengeID, f.otp(t), "ip")
	must(t, err)
	if response.AccessToken == "" || response.UserInfo.ID != f.userID.String() {
		t.Fatalf("verify response = %+v", response.UserInfo)
	}
	if _, err := f.service.ResendOTP(challengeID, "ip"); !errors.Is(err, ErrInvalidLoginChallenge) {
		t.Fatalf("challenge reuse error = %v, want ErrInvalidLoginChallenge", err)
	}
}

func TestLoginOTPAttemptsAreCumulative(t *testing.T) {
	f := newLoginFixture(t)
	challengeID := f.challenge(t)

	for attempt := range 5 {
		if attempt == 3 {
			// A new code must not grant new guesses.
			_, err := f.service.ResendOTP(challengeID, "ip")
			must(t, err)
		}
		if _, err := f.service.VerifyOTP(challengeID, "abcdef", "ip"); err == nil {
			t.Fatal("wrong OTP accepted")
		}
	}
	if _, err := f.service.VerifyOTP(challengeID, f.otp(t), "ip"); !errors.Is(err, utils.ErrOTPRateLimited) {
		t.Fatalf("error = %v, want ErrOTPRateLimited", err)
	}
}

func TestLoginOTPSendsAreLimited(t *testing.T) {
	f := newLoginFixture(t)
	challengeID := f.challenge(t) // send 1

	for range 4 {
		_, err := f.service.ResendOTP(challengeID, "ip")
		must(t, err)
	}
	if _, err := f.service.ResendOTP(challengeID, "ip"); !errors.Is(err, utils.ErrOTPRateLimited) {
		t.Fatalf("resend error = %v, want ErrOTPRateLimited", err)
	}
	if _, err := f.login(t, loginPassword); !errors.Is(err, utils.ErrOTPRateLimited) {
		t.Fatalf("login error = %v, want ErrOTPRateLimited", err)
	}
}

func TestPasswordGuessingIsLimited(t *testing.T) {
	f := newLoginFixture(t)

	for range 10 {
		if _, err := f.login(t, "wrong-password"); errors.Is(err, utils.ErrOTPRateLimited) || err == nil {
			t.Fatalf("unexpected result: %v", err)
		}
	}
	if _, err := f.login(t, loginPassword); !errors.Is(err, utils.ErrOTPRateLimited) {
		t.Fatalf("error = %v, want ErrOTPRateLimited", err)
	}
}
