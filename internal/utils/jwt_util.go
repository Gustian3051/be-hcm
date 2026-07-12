package utils

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"humadify/config"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
)

const (
	jwtIssuer   = "hcmosi-backend"
	jwtAudience = "hcmosi-frontend"

	accessTokenType  = "access"
	refreshTokenType = "refresh"

	accessTokenLifetime  = 24 * time.Hour
	refreshTokenLifetime = 7 * 24 * time.Hour
	resetTokenLifetime   = 15 * time.Minute
)

var (
	errInvalidToken        = errors.New("invalid token")
	errJWTSecretNotSet     = errors.New("JWT secret is not configured")
	errUnexpectedJWTMethod = errors.New("unexpected JWT signing method")
)

type CustomClaims struct {
	TokenType        string   `json:"token_type"`
	UserID           string   `json:"user_id"`
	EmployeeID       string   `json:"employee_id"`
	CompanyProfileID string   `json:"company_profile_id"`
	RoleID           string   `json:"role_id"`
	Role             string   `json:"role"`
	Permissions      []string `json:"permissions"`
	jwt.RegisteredClaims
}

func GenerateJWT(
	userID string,
	roleName string,
	companyProfileID string,
	roleID string,
	employeeID string,
	permissions []string,
) (string, error) {
	return generateCustomToken(
		accessTokenType,
		accessTokenLifetime,
		userID,
		roleName,
		companyProfileID,
		roleID,
		employeeID,
		permissions,
	)
}

func GenerateRefreshToken(
	userID string,
	roleName string,
	companyProfileID string,
	roleID string,
	employeeID string,
	permissions []string,
) (string, error) {
	return generateCustomToken(
		refreshTokenType,
		refreshTokenLifetime,
		userID,
		roleName,
		companyProfileID,
		roleID,
		employeeID,
		permissions,
	)
}

func generateCustomToken(
	tokenType string,
	lifetime time.Duration,
	userID string,
	roleName string,
	companyProfileID string,
	roleID string,
	employeeID string,
	permissions []string,
) (string, error) {
	secret, err := jwtSecret()
	if err != nil {
		return "", err
	}

	now := time.Now()
	claims := CustomClaims{
		TokenType:        tokenType,
		UserID:           userID,
		EmployeeID:       employeeID,
		CompanyProfileID: companyProfileID,
		RoleID:           roleID,
		Role:             roleName,
		Permissions:      permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Issuer:    jwtIssuer,
			Audience:  []string{jwtAudience},
			ExpiresAt: jwt.NewNumericDate(now.Add(lifetime)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

// ValidateJWT validates an access token used by authenticated API routes.
// Refresh tokens are deliberately rejected to prevent token-type confusion.
func ValidateJWT(tokenString string) (*CustomClaims, error) {
	return validateCustomToken(tokenString, accessTokenType)
}

// ValidateRefreshToken validates a refresh token. Keep this separate from
// ValidateJWT so an access token and refresh token cannot be interchanged.
func ValidateRefreshToken(tokenString string) (*CustomClaims, error) {
	return validateCustomToken(tokenString, refreshTokenType)
}

func validateCustomToken(tokenString, expectedTokenType string) (*CustomClaims, error) {
	if strings.TrimSpace(tokenString) == "" {
		return nil, fmt.Errorf("%w: token is empty", errInvalidToken)
	}

	secret, err := jwtSecret()
	if err != nil {
		return nil, err
	}

	claims := &CustomClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errUnexpectedJWTMethod
			}
			return secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errInvalidToken, err)
	}
	if !token.Valid {
		return nil, errInvalidToken
	}
	if claims.TokenType != expectedTokenType {
		return nil, fmt.Errorf("%w: unexpected token type", errInvalidToken)
	}
	if !claims.VerifyIssuer(jwtIssuer, true) || !claims.VerifyAudience(jwtAudience, true) {
		return nil, fmt.Errorf("%w: invalid issuer or audience", errInvalidToken)
	}
	if claims.ID == "" || claims.UserID == "" || claims.ExpiresAt == nil || claims.IssuedAt == nil {
		return nil, fmt.Errorf("%w: missing required claims", errInvalidToken)
	}

	return claims, nil
}

// ==============================================

type ResetPasswordClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func GenerateResetPasswordToken(userID, email string) (string, error) {
	secret, err := jwtSecret()
	if err != nil {
		return "", err
	}

	now := time.Now()
	claims := ResetPasswordClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Issuer:    jwtIssuer,
			Audience:  []string{jwtAudience},
			ExpiresAt: jwt.NewNumericDate(now.Add(resetTokenLifetime)),
			IssuedAt:  jwt.NewNumericDate(now),
			Subject:   "reset-password",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

func ValidateResetPasswordToken(tokenString string) (*ResetPasswordClaims, error) {
	if strings.TrimSpace(tokenString) == "" {
		return nil, fmt.Errorf("%w: token is empty", errInvalidToken)
	}

	secret, err := jwtSecret()
	if err != nil {
		return nil, err
	}

	claims := &ResetPasswordClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errUnexpectedJWTMethod
			}
			return secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errInvalidToken, err)
	}
	if !token.Valid {
		return nil, errInvalidToken
	}
	if !claims.VerifyIssuer(jwtIssuer, true) || !claims.VerifyAudience(jwtAudience, true) {
		return nil, fmt.Errorf("%w: invalid issuer or audience", errInvalidToken)
	}
	if claims.Subject != "reset-password" {
		return nil, fmt.Errorf("%w: invalid reset token subject", errInvalidToken)
	}
	if claims.ID == "" || claims.UserID == "" || claims.Email == "" || claims.ExpiresAt == nil || claims.IssuedAt == nil {
		return nil, fmt.Errorf("%w: missing required reset token claims", errInvalidToken)
	}

	return claims, nil
}

func jwtSecret() ([]byte, error) {
	if len(config.Cfg.JWTSecretBytes) == 0 {
		return nil, errJWTSecretNotSet
	}
	return config.Cfg.JWTSecretBytes, nil
}
