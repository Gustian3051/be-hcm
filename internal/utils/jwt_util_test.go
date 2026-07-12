package utils

import (
	"testing"

	"humadify/config"
)

func TestValidateJWTAcceptsAccessToken(t *testing.T) {
	setTestJWTSecret(t)

	token, err := GenerateJWT("user-id", "admin", "company-id", "role-id", "employee-id", []string{"read"})
	if err != nil {
		t.Fatalf("GenerateJWT() error = %v", err)
	}

	claims, err := ValidateJWT(token)
	if err != nil {
		t.Fatalf("ValidateJWT() error = %v", err)
	}
	if claims.TokenType != "access" || claims.UserID != "user-id" {
		t.Fatalf("ValidateJWT() claims = %#v", claims)
	}
}

func TestValidateJWTRejectsRefreshToken(t *testing.T) {
	setTestJWTSecret(t)

	token, err := GenerateRefreshToken("user-id", "admin", "company-id", "role-id", "employee-id", nil)
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error = %v", err)
	}
	if _, err := ValidateJWT(token); err == nil {
		t.Fatal("ValidateJWT() accepted a refresh token as an access token")
	}
}

func TestValidateRefreshTokenAcceptsRefreshToken(t *testing.T) {
	setTestJWTSecret(t)

	token, err := GenerateRefreshToken("user-id", "admin", "company-id", "role-id", "employee-id", nil)
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error = %v", err)
	}

	claims, err := ValidateRefreshToken(token)
	if err != nil {
		t.Fatalf("ValidateRefreshToken() error = %v", err)
	}
	if claims.TokenType != "refresh" || claims.UserID != "user-id" {
		t.Fatalf("ValidateRefreshToken() claims = %#v", claims)
	}
}

func TestValidateResetPasswordToken(t *testing.T) {
	setTestJWTSecret(t)

	token, err := GenerateResetPasswordToken("user-id", "user@example.com")
	if err != nil {
		t.Fatalf("GenerateResetPasswordToken() error = %v", err)
	}
	claims, err := ValidateResetPasswordToken(token)
	if err != nil {
		t.Fatalf("ValidateResetPasswordToken() error = %v", err)
	}
	if claims.UserID != "user-id" || claims.Email != "user@example.com" || claims.ID == "" {
		t.Fatalf("ValidateResetPasswordToken() claims = %#v", claims)
	}
}

func setTestJWTSecret(t *testing.T) {
	t.Helper()
	previous := config.Cfg.JWTSecretBytes
	config.Cfg.JWTSecretBytes = []byte("01234567890123456789012345678901")
	t.Cleanup(func() { config.Cfg.JWTSecretBytes = previous })
}
