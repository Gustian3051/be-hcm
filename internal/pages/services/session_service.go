package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"gorm.io/gorm"
)

// Refresh exchanges a refresh token for a new pair. A token works only once, and
// the role and permissions are read again from the database.
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*dto.AuthResponse, error) {
	claims, err := utils.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}
	if s.RedisClient == nil {
		return nil, errors.New("redis client is not initialized")
	}
	revoked, err := utils.IsSessionRevoked(ctx, s.RedisClient, claims.UserID, claims.IssuedAt.Time)
	if err != nil {
		return nil, err
	}
	if revoked {
		return nil, ErrInvalidRefreshToken
	}
	unused, err := s.RedisClient.SetNX(ctx, "blacklist:"+claims.ID, "true", time.Until(claims.ExpiresAt.Time)).Result()
	if err != nil {
		return nil, fmt.Errorf("rotate refresh token: %w", err)
	}
	if !unused {
		return nil, ErrInvalidRefreshToken
	}

	var user models.User
	err = s.DB.WithContext(ctx).Preload("Employees.Role").First(&user, "id = ?", claims.UserID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInvalidRefreshToken
	}
	if err != nil {
		return nil, fmt.Errorf("load user: %w", err)
	}

	var employeeID, roleID, roleName, companyID, name string
	if user.CompanyProfileID != nil {
		companyID = user.CompanyProfileID.String()
	}
	if len(user.Employees) > 0 {
		employee := user.Employees[0]
		employeeID, roleID, name = employee.ID.String(), employee.RoleID.String(), employee.FullName
		if employee.Role != nil {
			roleName = employee.Role.Name
		}
	}
	permissions, err := s.PermissionForUser.GetPermissionsForUser(ctx, &user)
	if err != nil {
		return nil, fmt.Errorf("load permissions: %w", err)
	}
	names := make([]string, len(permissions))
	for i, permission := range permissions {
		names[i] = permission.Name
	}

	access, err := utils.GenerateJWT(user.ID.String(), roleName, companyID, roleID, employeeID, names)
	if err != nil {
		return nil, err
	}
	refresh, err := utils.GenerateRefreshToken(user.ID.String(), roleName, companyID, roleID, employeeID, names)
	if err != nil {
		return nil, err
	}

	return &dto.AuthResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		NeedsProfile: user.NeedsProfile,
		UserInfo: dto.UserInfo{
			ID: user.ID.String(), EmployeeID: employeeID, Name: name, Email: user.Email,
			Role: roleName, Permission: permissions, Verified: user.IsVerified,
		},
	}, nil
}

// RevokeRefreshToken ends a refresh token at logout. Invalid tokens are ignored.
func (s *AuthService) RevokeRefreshToken(ctx context.Context, refreshToken string) error {
	claims, err := utils.ValidateRefreshToken(refreshToken)
	if err != nil || s.RedisClient == nil {
		return nil
	}
	return s.RedisClient.Set(ctx, "blacklist:"+claims.ID, "true", time.Until(claims.ExpiresAt.Time)).Err()
}
