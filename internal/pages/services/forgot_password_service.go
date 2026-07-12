package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var (
	ErrInvalidResetToken = errors.New("invalid or expired reset token")
	ErrInvalidOTP        = errors.New("invalid or expired OTP")
	ErrPasswordsMismatch = errors.New("passwords do not match")
)

type ForgotPasswordServiceInterface interface {
	RequestForgotPassword(ctx context.Context, req dto.ForgotPasswordRequest, ipAddress string) (*dto.ForgotPasswordResponse, error)
	VerifyOTPPassword(ctx context.Context, req dto.VerifyOTPRequest, userID uuid.UUID, ipAddress string) (*dto.VerifyOTPPasswordResponse, error)
	ResendOTPPassword(ctx context.Context, userID uuid.UUID, ipAddress string) (*dto.ResendOTPResponse, error)
	ResetPassword(ctx context.Context, token string, req dto.ResetPasswordRequest, ipAddress string) (*dto.ResetPasswordResponse, error)
}

type ForgotPasswordService struct {
	DB          *gorm.DB
	RedisClient *redis.Client
}

func NewForgotPasswordService(db *gorm.DB, redisClient *redis.Client) *ForgotPasswordService {
	return &ForgotPasswordService{DB: db, RedisClient: redisClient}
}

func (s *ForgotPasswordService) RequestForgotPassword(ctx context.Context, req dto.ForgotPasswordRequest, ipAddress string) (*dto.ForgotPasswordResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	var user models.User
	if err := s.DB.WithContext(ctx).Where("LOWER(email) = ?", email).First(&user).Error; err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}

	if _, err := utils.SendResetPasswordOTP(ctx, s.RedisClient, user.Email); err != nil {
		return nil, fmt.Errorf("send reset OTP: %w", err)
	}

	companyID := userCompanyID(user)
	if err := utils.LogAction(s.DB.WithContext(ctx), user.ID, companyID, "forgot password OTP sent", ipAddress); err != nil {
		return nil, fmt.Errorf("log forgot password request: %w", err)
	}

	return &dto.ForgotPasswordResponse{
		UserID:  user.ID,
		Message: "OTP has been sent to your email",
	}, nil
}

func (s *ForgotPasswordService) VerifyOTPPassword(ctx context.Context, req dto.VerifyOTPRequest, userID uuid.UUID, ipAddress string) (*dto.VerifyOTPPasswordResponse, error) {
	var user models.User
	if err := s.DB.WithContext(ctx).First(&user, "id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}

	if err := utils.VerifyResetPasswordOTP(ctx, s.RedisClient, user.Email, req.OTP); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidOTP, err)
	}

	resetToken, err := utils.GenerateResetPasswordToken(user.ID.String(), user.Email)
	if err != nil {
		return nil, fmt.Errorf("generate reset token: %w", err)
	}

	if err := utils.LogAction(s.DB.WithContext(ctx), user.ID, userCompanyID(user), "verified reset password OTP", ipAddress); err != nil {
		return nil, fmt.Errorf("log OTP verification: %w", err)
	}

	return &dto.VerifyOTPPasswordResponse{
		Message:    "OTP verified successfully",
		ResetToken: resetToken,
	}, nil
}

func (s *ForgotPasswordService) ResendOTPPassword(ctx context.Context, userID uuid.UUID, ipAddress string) (*dto.ResendOTPResponse, error) {
	var user models.User
	if err := s.DB.WithContext(ctx).First(&user, "id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}

	if _, err := utils.SendResetPasswordOTP(ctx, s.RedisClient, user.Email); err != nil {
		return nil, fmt.Errorf("resend reset OTP: %w", err)
	}
	if err := utils.LogAction(s.DB.WithContext(ctx), user.ID, userCompanyID(user), "forgot password OTP resent", ipAddress); err != nil {
		return nil, fmt.Errorf("log OTP resend: %w", err)
	}

	return &dto.ResendOTPResponse{Message: "OTP resent successfully"}, nil
}

func (s *ForgotPasswordService) ResetPassword(ctx context.Context, token string, req dto.ResetPasswordRequest, ipAddress string) (*dto.ResetPasswordResponse, error) {
	if req.NewPassword != req.ConfirmPassword {
		return nil, ErrPasswordsMismatch
	}

	claims, err := utils.ValidateResetPasswordToken(token)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidResetToken, err)
	}
	if s.RedisClient == nil {
		return nil, errors.New("redis client is not initialized")
	}

	ttl := time.Until(claims.ExpiresAt.Time)
	if ttl <= 0 {
		return nil, ErrInvalidResetToken
	}
	usedKey := "reset-token-used:" + claims.ID
	claimed, err := s.RedisClient.SetNX(ctx, usedKey, "1", ttl).Result()
	if err != nil {
		return nil, fmt.Errorf("claim reset token: %w", err)
	}
	if !claimed {
		return nil, ErrInvalidResetToken
	}

	succeeded := false
	defer func() {
		if !succeeded {
			_ = s.RedisClient.Del(ctx, usedKey).Err()
		}
	}()

	passwordHash, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.Where("id = ?", claims.UserID).First(&user).Error; err != nil {
			return fmt.Errorf("find user: %w", err)
		}
		if !strings.EqualFold(user.Email, claims.Email) {
			return ErrInvalidResetToken
		}

		if err := tx.Model(&user).Updates(map[string]interface{}{
			"password":   passwordHash,
			"updated_at": time.Now(),
		}).Error; err != nil {
			return fmt.Errorf("update password: %w", err)
		}
		if err := utils.LogAction(tx, user.ID, userCompanyID(user), "reset password", ipAddress); err != nil {
			return fmt.Errorf("log password reset: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	succeeded = true
	return &dto.ResetPasswordResponse{Message: "Password has been reset successfully"}, nil
}

func userCompanyID(user models.User) uuid.UUID {
	if user.CompanyProfileID == nil {
		return uuid.Nil
	}
	return *user.CompanyProfileID
}
