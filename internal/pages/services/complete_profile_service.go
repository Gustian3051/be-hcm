package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var ErrProfileAlreadyCompleted = errors.New("profile already completed")

type CompleteProfileServiceInterface interface {
	CompleteProfile(
		ctx context.Context,
		userID uuid.UUID,
		req dto.CompleteProfileRequest,
		enforcer *casbin.Enforcer,
		ipAddress string,
	) (*dto.AuthResponse, error)
}

type CompleteProfileService struct {
	DB    *gorm.DB
	Redis *redis.Client
}

func NewCompleteProfileService(db *gorm.DB, redisClient *redis.Client) CompleteProfileServiceInterface {
	return &CompleteProfileService{
		DB:    db,
		Redis: redisClient,
	}
}

func (s *CompleteProfileService) CompleteProfile(
	ctx context.Context,
	userID uuid.UUID,
	req dto.CompleteProfileRequest,
	enforcer *casbin.Enforcer,
	ipAddress string,
) (*dto.AuthResponse, error) {
	if s.DB == nil {
		return nil, errors.New("database is not initialized")
	}
	if enforcer == nil {
		return nil, errors.New("authorization service is not initialized")
	}

	var response *dto.AuthResponse
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.First(&user, "id = ?", userID).Error; err != nil {
			return fmt.Errorf("find user: %w", err)
		}
		if !user.NeedsProfile {
			return ErrProfileAlreadyCompleted
		}

		company, err := utils.CreateCompany(tx, req.CompanyName)
		if err != nil {
			return fmt.Errorf("create company: %w", err)
		}
		if err := utils.SeedWorkDays(tx, company.ID); err != nil {
			return fmt.Errorf("seed work days: %w", err)
		}

		user.CompanyProfileID = &company.ID
		user.NeedsProfile = false
		if err := tx.Save(&user).Error; err != nil {
			return fmt.Errorf("update user: %w", err)
		}

		employee, err := utils.CreateEmployee(tx, user, *company, req)
		if err != nil {
			return fmt.Errorf("create employee: %w", err)
		}
		employee.FullName = req.Name
		if err := tx.Save(&employee).Error; err != nil {
			return fmt.Errorf("update employee: %w", err)
		}
		if err := utils.CreateLeaveTicket(tx, company.ID, employee.ID, 12); err != nil {
			return fmt.Errorf("create leave balance: %w", err)
		}

		var totalEmployees int64
		if err := tx.Model(&models.Employee{}).
			Where("company_profile_id = ?", company.ID).
			Count(&totalEmployees).Error; err != nil {
			return fmt.Errorf("count employees: %w", err)
		}
		company.EmployeeCount = int(totalEmployees)
		if err := tx.Save(&company).Error; err != nil {
			return fmt.Errorf("update company employee count: %w", err)
		}

		packageHistory, err := ensureTrialPackage(tx, company)
		if err != nil {
			return err
		}

		role, err := utils.CreateAdminRole(tx, user, *company)
		if err != nil {
			return fmt.Errorf("create admin role: %w", err)
		}
		if err := utils.SeedDefaultPermissions(tx, company.ID); err != nil {
			return fmt.Errorf("seed default permissions: %w", err)
		}
		if err := tx.Preload("Permissions").First(&role, "id = ?", role.ID).Error; err != nil {
			return fmt.Errorf("load role permissions: %w", err)
		}

		domain := "company:" + company.ID.String()
		roleKey := "role:" + role.Name + "_" + company.ID.String()
		userKey := "user:" + user.ID.String()
		if _, err := enforcer.AddPolicy(roleKey, domain, "*", "*"); err != nil {
			return fmt.Errorf("add admin policy: %w", err)
		}
		if _, err := enforcer.AddGroupingPolicy(userKey, roleKey, domain); err != nil {
			return fmt.Errorf("assign admin role: %w", err)
		}
		if err := enforcer.SavePolicy(); err != nil {
			return fmt.Errorf("save authorization policy: %w", err)
		}

		permissionNames := make([]string, len(role.Permissions))
		permissionInfos := make([]dto.PermissionInfo, len(role.Permissions))
		for i, permission := range role.Permissions {
			permissionNames[i] = permission.Name
			permissionInfos[i] = dto.PermissionInfo{
				ID:       permission.ID.String(),
				Name:     permission.Name,
				Action:   permission.Action,
				Resource: permission.Resource,
			}
		}

		accessToken, err := utils.GenerateJWT(
			user.ID.String(),
			role.Name,
			company.ID.String(),
			role.ID.String(),
			employee.ID.String(),
			permissionNames,
		)
		if err != nil {
			return fmt.Errorf("generate access token: %w", err)
		}

		if err := utils.LogAction(tx, user.ID, company.ID, "completed profile", ipAddress); err != nil {
			return fmt.Errorf("write audit log: %w", err)
		}

		response = buildCompleteProfileResponse(
			accessToken,
			user,
			employee,
			role,
			company,
			packageHistory,
			permissionInfos,
		)
		return nil
	})
	if err != nil {
		return nil, err
	}

	if s.Redis != nil {
		if err := s.Redis.Del(ctx, "user_profile_complete:"+userID.String()).Err(); err != nil {
			log.Printf("[WARN] failed to clear profile cache for user %s: %v", userID, err)
		}
	}

	return response, nil
}

func ensureTrialPackage(tx *gorm.DB, company *models.CompanyProfile) (*models.CompanyPackageHistory, error) {
	var history models.CompanyPackageHistory
	err := tx.Preload("Package").
		Where("company_profile_id = ? AND is_trial = TRUE", company.ID).
		First(&history).Error
	if err == nil {
		return &history, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("find trial package: %w", err)
	}

	var basicPackage models.Package
	if err := tx.Where("name = ?", "Basic").First(&basicPackage).Error; err != nil {
		return nil, fmt.Errorf("load Basic package: %w", err)
	}

	now := time.Now()
	endDate := now.AddDate(0, 0, basicPackage.DurationDays)
	history = models.CompanyPackageHistory{
		ID:               uuid.New(),
		CompanyProfileID: company.ID,
		PackageID:        basicPackage.ID,
		Package:          &basicPackage,
		StartDate:        now,
		EndDate:          &endDate,
		IsTrial:          true,
		IsActive:         true,
	}
	if err := tx.Create(&history).Error; err != nil {
		return nil, fmt.Errorf("create trial package: %w", err)
	}

	company.CurrentPackageID = &basicPackage.ID
	company.CurrentPackage = &basicPackage
	if err := tx.Save(company).Error; err != nil {
		return nil, fmt.Errorf("update current package: %w", err)
	}

	return &history, nil
}

func buildCompleteProfileResponse(
	accessToken string,
	user models.User,
	employee *models.Employee,
	role *models.Role,
	company *models.CompanyProfile,
	history *models.CompanyPackageHistory,
	permissions []dto.PermissionInfo,
) *dto.AuthResponse {
	endDate := ""
	if history.EndDate != nil {
		endDate = history.EndDate.Format("02 January 2006")
	}

	packageName := ""
	if history.Package != nil {
		packageName = history.Package.Name
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		OtpRequest:   false,
		NeedsProfile: false,
		UserInfo: dto.UserInfo{
			ID:         user.ID.String(),
			EmployeeID: employee.ID.String(),
			Name:       employee.FullName,
			Email:      user.Email,
			Role:       role.Name,
			Permission: permissions,
			Verified:   user.IsVerified,
		},
		CompanyInfo: dto.CompanyInfo{
			ID:            company.ID.String(),
			CompanyName:   company.Name,
			IsActive:      history.IsActive,
			IsTrial:       history.IsTrial,
			EmployeeCount: company.EmployeeCount,
			StartDate:     history.StartDate.Format("02 January 2006"),
			EndDate:       endDate,
			PackageName:   packageName,
		},
	}
}
