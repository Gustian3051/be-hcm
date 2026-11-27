package services

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"strings"
	"time"

	"firebase.google.com/go/v4/auth"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AuthServiceInterface interface {
	VerifyFirebaseIDToken(idToken string) (*auth.Token, error)
	HandleOAuth(idToken, ipAddress string) (*dto.AuthResponse, error)
	VerifyOTP(challengeID uuid.UUID, otp, ipAddress string) (*dto.AuthResponse, error)
	ResendOTP(challengeID uuid.UUID, ipAddress string) (*dto.ResendOTPResponse, error)
	LoginManual(req dto.LoginRequest, ipAddress string) (*dto.AuthResponse, error)
	Logout(ctx context.Context, tokenStr, ipAddress string) error
	Refresh(ctx context.Context, refreshToken string) (*dto.AuthResponse, error)
	RevokeRefreshToken(ctx context.Context, refreshToken string) error
}

type AuthService struct {
	PermissionForUser  RolePermissionServiceInterface
	CompanyInfoForUser CompanyProfileServiceInterface
	FirebaseClient     *auth.Client
	RedisClient        *redis.Client
	DB                 *gorm.DB
}

func NewAuthService(
	permissionForUser RolePermissionServiceInterface,
	companyInfoForUser CompanyProfileServiceInterface,
	rc *redis.Client,
	fc *auth.Client,
	db *gorm.DB,
) AuthServiceInterface {
	return &AuthService{
		PermissionForUser:  permissionForUser,
		CompanyInfoForUser: companyInfoForUser,
		RedisClient:        rc,
		FirebaseClient:     fc,
		DB:                 db,
	}
}

func (s *AuthService) VerifyFirebaseIDToken(idToken string) (*auth.Token, error) {
	ctx := context.Background()
	token, err := s.FirebaseClient.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, err
	}
	return token, nil
}

func (s *AuthService) HandleOAuth(idToken, ipAddress string) (*dto.AuthResponse, error) {
	ctx := context.Background()

	fbToken, err := s.VerifyFirebaseIDToken(idToken)
	if err != nil {
		return nil, fmt.Errorf("invalid firebase token: %w", err)
	}

	email, ok := fbToken.Claims["email"].(string)
	if !ok || email == "" {
		return nil, errors.New("email tidak ditemukan di firebase token")
	}
	email = strings.ToLower(email)

	var user models.User
	result := s.DB.WithContext(ctx).
		Where("email = ?", email).
		Preload("Employees.Role").
		Preload("Employees.Shift").
		Find(&user)

	if result.Error != nil {
		return nil, fmt.Errorf("failed fetch user: %w", result.Error)
	}

	password, err := utils.GeneratePassword(10)
	if err != nil {
		return nil, fmt.Errorf("failed generate password: %w", err)
	}
	passwordHash, err := utils.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash generated password: %w", err)
	}
	if user.ID == uuid.Nil {
		err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			user = models.User{
				Email:        email,
				Password:     passwordHash,
				IsVerified:   false,
				NeedsProfile: true,
			}

			if err := tx.Create(&user).Error; err != nil {
				return fmt.Errorf("failed create user: %w", err)
			}
			return nil
		})

		if err != nil {
			return nil, err
		}
	}

	challengeID, err := s.startLoginChallenge(ctx, &user)
	if err != nil {
		return nil, err
	}

	_ = utils.LogAction(s.DB, user.ID, uuid.Nil, "OAuth Login Requested", ipAddress)

	var (
		employeeID string
		roleName   string
		fullName   string
	)

	if len(user.Employees) > 0 {
		e := user.Employees[0]

		employeeID = e.ID.String()
		fullName = e.FullName

		if e.Role != nil {
			roleName = e.Role.Name
		} else {
			roleName = ""
		}
	} else {
		employeeID = ""
		fullName = ""
		roleName = ""
	}

	perms, err := s.PermissionForUser.GetPermissionsForUser(ctx, &user)
	if err != nil {
		return nil, fmt.Errorf("failed get permissions: %w", err)
	}

	companyInfo, err := s.CompanyInfoForUser.GetCompanyForUser(ctx, &user)
	if err != nil {
		return nil, fmt.Errorf("failed fetch company info: %w", err)
	}

	return &dto.AuthResponse{
		AccessToken:  "",
		RefreshToken: "",
		OtpRequest:   true,
		NeedsProfile: user.NeedsProfile,
		UserInfo: dto.UserInfo{
			// The pre-OTP ID is the login challenge, not the user ID.
			ID:         challengeID.String(),
			EmployeeID: employeeID,
			Name:       fullName,
			Email:      user.Email,
			Role:       roleName,
			Permission: perms,
			Verified:   user.IsVerified,
		},
		CompanyInfo: companyInfo,
	}, nil
}

func (s *AuthService) LoginManual(req dto.LoginRequest, ipAddress string) (*dto.AuthResponse, error) {
	ctx := context.Background()

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if err := utils.ConsumeLimit(ctx, s.RedisClient, passwordAttemptKey(email), maxPasswordAttempts, passwordAttemptWindow); err != nil {
		return nil, err
	}

	var user models.User

	err := s.DB.WithContext(ctx).
		Where("email = ?", strings.ToLower(req.Email)).
		Preload("Employees.Role").
		Preload("Employees.Shift").
		First(&user).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInvalidCredentials
	}

	if err != nil {
		return nil, fmt.Errorf("failed fetch user: %w", err)
	}

	passwordMatched, passwordNeedsRehash := utils.VerifyStoredPassword(req.Password, user.Password)
	if !passwordMatched {
		return nil, ErrInvalidCredentials
	}

	if err := s.RedisClient.Del(ctx, passwordAttemptKey(email)).Err(); err != nil {
		return nil, fmt.Errorf("clear login attempts: %w", err)
	}

	// Transparently migrate a legacy plaintext password after a successful login.
	if passwordNeedsRehash {
		hash, hashErr := utils.HashPassword(req.Password)
		if hashErr != nil {
			return nil, fmt.Errorf("hash legacy password: %w", hashErr)
		}
		if err := s.DB.WithContext(ctx).Model(&user).Update("password", hash).Error; err != nil {
			return nil, fmt.Errorf("migrate legacy password: %w", err)
		}
	}

	challengeID, err := s.startLoginChallenge(ctx, &user)
	if err != nil {
		return nil, err
	}

	_ = utils.LogAction(s.DB, user.ID, uuid.Nil, "Manual Login Requested", ipAddress)

	var (
		employeeID string
		roleName   string
		fullName   string
	)
	var perms []dto.PermissionInfo

	if len(user.Employees) > 0 {
		e := user.Employees[0]
		employeeID = e.ID.String()
		fullName = e.FullName

		if e.Role != nil {
			roleName = e.Role.Name

			perms, err = s.PermissionForUser.GetPermissionsForUser(ctx, &user)
			if err != nil {
				return nil, fmt.Errorf("failed get permissions: %w", err)
			}
		}
	} else {
		employeeID = ""
		fullName = ""
		roleName = ""
		perms = []dto.PermissionInfo{}
	}

	companyInfo, err := s.CompanyInfoForUser.GetCompanyForUser(ctx, &user)
	if err != nil {
		return nil, fmt.Errorf("failed fetch company info: %w", err)
	}

	return &dto.AuthResponse{
		AccessToken:  "",
		RefreshToken: "",
		OtpRequest:   true,
		NeedsProfile: user.NeedsProfile,
		UserInfo: dto.UserInfo{
			// The pre-OTP ID is the login challenge, not the user ID.
			ID:         challengeID.String(),
			EmployeeID: employeeID,
			Name:       fullName,
			Email:      user.Email,
			Role:       roleName,
			Permission: perms,
			Verified:   user.IsVerified,
		},
		CompanyInfo: companyInfo,
	}, nil
}

func (s *AuthService) VerifyOTP(challengeID uuid.UUID, otp, ipAddress string) (*dto.AuthResponse, error) {
	ctx := context.Background()

	userID, err := s.challengeUserID(ctx, challengeID)
	if err != nil {
		return nil, err
	}
	// Counted before comparing, and kept across resends and challenges.
	if err := utils.ConsumeLimit(ctx, s.RedisClient, otpAttemptKey(userID.String()), maxLoginOTPAttempts, loginOTPAttemptWindow); err != nil {
		return nil, err
	}

	otpData, err := utils.GetOTP(ctx, s.RedisClient, userID.String())
	if err != nil || otpData == nil {
		return nil, errors.New("otp expired or invalid")
	}

	if len(otpData.Code) != len(otp) || subtle.ConstantTimeCompare([]byte(otpData.Code), []byte(otp)) != 1 {
		return nil, errors.New("invalid otp")
	}

	var user models.User
	err = s.DB.WithContext(ctx).
		Where("id = ?", userID).
		Preload("Employees.Role").
		Preload("Employees.Shift").
		First(&user).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed fetch user: %w", err)
	}

	var (
		fullName, roleName, employeeID string
	)
	var empID uuid.UUID
	var roleID uuid.UUID
	var perms []dto.PermissionInfo

	if len(user.Employees) > 0 {
		emp := user.Employees[0]
		fullName = emp.FullName
		employeeID = emp.ID.String()
		empID = emp.ID

		if emp.Role != nil {
			roleName = emp.Role.Name
			roleID = emp.RoleID

			perms, err = s.PermissionForUser.GetPermissionsForUser(ctx, &user)
			if err != nil {
				return nil, fmt.Errorf("failed get permissions: %w", err)
			}
		}
	} else {
		fullName = user.Email
		employeeID = ""
		roleName = ""
		perms = []dto.PermissionInfo{}
		roleID = uuid.Nil
		empID = uuid.Nil
	}

	var companyInfo dto.CompanyInfo
	if user.CompanyProfileID != nil && *user.CompanyProfileID != uuid.Nil {
		companyInfo, err = s.CompanyInfoForUser.GetCompanyForUser(ctx, &user)
		if err != nil {
			return nil, fmt.Errorf("failed get company info: %w", err)
		}
	}

	permissionNames := make([]string, len(perms))
	for i, p := range perms {
		permissionNames[i] = p.Name
	}

	companyIDStr := ""
	if user.CompanyProfileID != nil {
		companyIDStr = user.CompanyProfileID.String()
	}

	accessToken, err := utils.GenerateJWT(
		user.ID.String(),
		roleName,
		companyIDStr,
		roleID.String(),
		empID.String(),
		permissionNames,
	)
	if err != nil {
		return nil, err
	}

	refreshToken, err := utils.GenerateRefreshToken(
		user.ID.String(),
		roleName,
		companyIDStr,
		roleID.String(),
		empID.String(),
		permissionNames,
	)
	if err != nil {
		return nil, err
	}

	if !user.IsVerified {
		if err := s.DB.WithContext(ctx).
			Model(&user).
			Update("is_verified", true).Error; err != nil {
			return nil, fmt.Errorf("failed update user verified: %w", err)
		}
		user.IsVerified = true
	}

	// Only the request that removes the challenge may use it.
	consumed, err := s.RedisClient.Del(ctx, loginChallengePrefix+challengeID.String()).Result()
	if err != nil {
		return nil, fmt.Errorf("consume login challenge: %w", err)
	}
	if consumed == 0 {
		return nil, ErrInvalidLoginChallenge
	}
	if err := s.RedisClient.Del(ctx, otpAttemptKey(userID.String())).Err(); err != nil {
		return nil, fmt.Errorf("clear OTP attempts: %w", err)
	}
	if err := utils.DeleteOTP(ctx, s.RedisClient, user.ID.String()); err != nil {
		return nil, fmt.Errorf("delete verified OTP: %w", err)
	}
	if err := utils.LogAction(s.DB, user.ID, uuid.Nil, "Login Success", ipAddress); err != nil {
		return nil, fmt.Errorf("log login success: %w", err)
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		OtpRequest:   false,
		NeedsProfile: user.NeedsProfile,
		UserInfo: dto.UserInfo{
			ID:         user.ID.String(),
			EmployeeID: employeeID,
			Name:       fullName,
			Email:      user.Email,
			Role:       roleName,
			Permission: perms,
			Verified:   user.IsVerified,
		},
		CompanyInfo: companyInfo,
	}, nil
}

func (s *AuthService) ResendOTP(challengeID uuid.UUID, ipAddress string) (*dto.ResendOTPResponse, error) {
	ctx := context.Background()
	userID, err := s.challengeUserID(ctx, challengeID)
	if err != nil {
		return nil, err
	}
	var user models.User
	if err := s.DB.WithContext(ctx).First(&user, "id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("user tidak ditemukan: %w", err)
	}
	if err := s.sendLoginOTP(ctx, &user); err != nil {
		return nil, err
	}
	if err := s.RedisClient.Expire(ctx, loginChallengePrefix+challengeID.String(), loginChallengeTTL).Err(); err != nil {
		return nil, fmt.Errorf("extend login challenge: %w", err)
	}
	_ = utils.LogAction(s.DB, userID, uuid.Nil, "Resend OTP", ipAddress)

	return &dto.ResendOTPResponse{
		Message: "berhasil mengirim ulang otp",
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, tokenStr, ipAddress string) error {
	claims, err := utils.ValidateJWT(tokenStr)
	if err != nil {
		return fmt.Errorf("token tidak valid: %w", err)
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return fmt.Errorf("format user ID tidak valid: %w", err)
	}

	if s.RedisClient == nil {
		return errors.New("redis client is not initialized")
	}

	blacklistKey := "blacklist:" + claims.ID
	isBlacklisted, err := s.RedisClient.Exists(ctx, blacklistKey).Result()
	if err != nil {
		return fmt.Errorf("check token blacklist: %w", err)
	}
	if isBlacklisted > 0 {
		return errors.New("token sudah tidak aktif")
	}

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&user, "id = ?", userID).Error; err != nil {
			return fmt.Errorf("user tidak ditemukan: %w", err)
		}

		ttl := time.Until(claims.ExpiresAt.Time)
		if ttl <= 0 {
			return errors.New("token sudah kadaluarsa")
		}

		if err := s.RedisClient.Set(ctx, blacklistKey, "true", ttl).Err(); err != nil {
			return fmt.Errorf("gagal memasukkan token ke blacklist: %w", err)
		}

		companyID := uuid.Nil
		if user.CompanyProfileID != nil {
			companyID = *user.CompanyProfileID
		}

		_ = utils.LogAction(tx, userID, companyID, "Logout", ipAddress)

		return nil
	})

	return err
}
