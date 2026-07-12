package utils

import (
	"errors"
	"fmt"
	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"strings"

	"time"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrCompanyNameTaken = errors.New("company name already registered")

func CreateCompany(db *gorm.DB, name string) (*models.CompanyProfile, error) {
	if db == nil {
		return nil, errors.New("database is nil")
	}

	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("company name is required")
	}

	// Serializes registration so the company name and generated code stay unique.
	if err := db.Exec("SELECT pg_advisory_xact_lock(?)", int64(72667401)).Error; err != nil {
		return nil, fmt.Errorf("lock company registration: %w", err)
	}

	var existing models.CompanyProfile
	err := db.Where("LOWER(name) = LOWER(?)", name).First(&existing).Error
	if err == nil {
		return nil, ErrCompanyNameTaken
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("check company name: %w", err)
	}

	var basicPackage models.Package
	if err := db.Where("name = ?", "Basic").First(&basicPackage).Error; err != nil {
		return nil, fmt.Errorf("load Basic package: %w", err)
	}

	var lastCompany models.CompanyProfile
	lastNumber := 0
	err = db.Where("id_company IS NOT NULL").Order("id_company DESC").First(&lastCompany).Error
	if err == nil && lastCompany.IDCompany != nil {
		if _, scanErr := fmt.Sscanf(*lastCompany.IDCompany, "HD-%04d", &lastNumber); scanErr != nil {
			return nil, fmt.Errorf("parse last company code: %w", scanErr)
		}
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("load last company code: %w", err)
	}

	companyCode := fmt.Sprintf("HD-%04d", lastNumber+1)
	now := time.Now()
	trialEnd := now.AddDate(0, 0, basicPackage.DurationDays)
	company := models.CompanyProfile{
		ID:                 uuid.New(),
		IDCompany:          &companyCode,
		CurrentPackageID:   &basicPackage.ID,
		CurrentPackage:     &basicPackage,
		Name:               name,
		EmployeeCount:      0,
		BussinessType:      "-",
		EmailAddress:       helpers.StrPtr("-"),
		PhoneNumberCompany: helpers.StrPtr("-"),
		Website:            helpers.StrPtr("-"),
		FoundedYear:        helpers.StrPtr("-"),
		Instagram:          helpers.StrPtr("-"),
		Facebook:           helpers.StrPtr("-"),
		Youtube:            helpers.StrPtr("-"),
		RegionCode:         helpers.StrPtr("-"),
		Address:            helpers.StrPtr("-"),
		OwnerName:          helpers.StrPtr("-"),
		OwnerPosition:      helpers.StrPtr("-"),
		OwnerEmail:         helpers.StrPtr("-"),
		OwnerPhoneNumber:   helpers.StrPtr("-"),
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	if err := db.Create(&company).Error; err != nil {
		return nil, fmt.Errorf("create company: %w", err)
	}

	history := models.CompanyPackageHistory{
		ID:               uuid.New(),
		CompanyProfileID: company.ID,
		PackageID:        basicPackage.ID,
		Package:          &basicPackage,
		StartDate:        now,
		EndDate:          &trialEnd,
		IsTrial:          true,
		IsActive:         true,
		CreatedAt:        now,
	}
	if err := db.Create(&history).Error; err != nil {
		return nil, fmt.Errorf("create company package history: %w", err)
	}

	return &company, nil
}

func CreateLeaveTicket(tx *gorm.DB, companyID, employeeID uuid.UUID, maxQuantity int) error {
	// defensive checks
	if tx == nil {
		return fmt.Errorf("tx is nil")
	}
	if employeeID == uuid.Nil || companyID == uuid.Nil {
		return fmt.Errorf("companyID or employeeID is nil")
	}
	currentYear := time.Now().Year()

	// count existing tickets: ARG ORDER MUST MATCH PLACEHOLDERS
	var count int64
	err := tx.Model(&models.LeaveBalance{}).
		Where("employee_id = ? AND year = ?", employeeID, currentYear).
		Count(&count).Error
	if err != nil {
		return fmt.Errorf("failed to check existing leave ticket: %w", err)
	}
	if count > 0 {
		// sudah ada, skip
		return nil
	}

	lt := models.LeaveBalance{
		ID:               uuid.New(),
		CompanyProfileID: companyID,
		EmployeeID:       employeeID,
		Year:             currentYear,
		MaxQuantity:      maxQuantity,
		Used:             0,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := tx.Create(&lt).Error; err != nil {
		return fmt.Errorf("failed to create leave ticket: %w", err)
	}
	return nil
}

func CreateEmployee(db *gorm.DB, user models.User, company models.CompanyProfile, req dto.CompleteProfileRequest) (*models.Employee, error) {
	var employee models.Employee

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ? AND company_profile_id = ?", user.ID, company.ID).
			First(&employee).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				role, err := CreateAdminRole(tx, user, company)
				if err != nil {
					return fmt.Errorf("failed to get or create admin role: %w", err)
				}

				now := time.Now()

				employee = models.Employee{
					ID:               uuid.New(),
					UserID:           user.ID,
					CompanyProfileID: company.ID,
					RoleID:           role.ID,
					FullName:         req.Name,
					DepartmentID:     nil,
					PositionID:       nil,
					ShiftID:          nil,
					Status:           "active",
					CreatedAt:        now,
				}

				if err := tx.Create(&employee).Error; err != nil {
					return fmt.Errorf("failed to create employee: %w", err)
				}
			} else {
				return fmt.Errorf("failed to query employee: %w", err)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &employee, nil
}

func CreateAdminRole(db *gorm.DB, user models.User, company models.CompanyProfile) (*models.Role, error) {
	var role models.Role

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Where("name = ? AND company_profile_id = ?", "Admin", company.ID).
			Preload("Permissions").
			First(&role).Error; err != nil {

			if err == gorm.ErrRecordNotFound {
				now := time.Now()
				role = models.Role{
					ID:               uuid.New(),
					CompanyProfileID: company.ID,
					Name:             "Admin",
					Description:      "Administrator role with full permissions",
					CreatedAt:        now,
					UpdatedAt:        now,
				}

				if err := tx.Create(&role).Error; err != nil {
					return fmt.Errorf("failed to create admin role: %w", err)
				}
			} else {
				return fmt.Errorf("failed to query admin role: %w", err)
			}
		}

		allPermission, err := SeedAdminPermission(tx, company.ID)
		if err != nil {
			return fmt.Errorf("failed to seed admin permission: %w", err)
		}

		var hasPermission bool
		for _, p := range role.Permissions {
			if p.ID == allPermission.ID {
				hasPermission = true
				break
			}
		}
		if !hasPermission {
			if err := tx.Model(&role).Association("Permissions").Append(allPermission); err != nil {
				return fmt.Errorf("failed to assign all:all permission to admin role: %w", err)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &role, nil
}

func GetUserPermissions(enforcer *casbin.Enforcer, role string) ([]dto.PermissionInfo, error) {
	policies, err := enforcer.GetFilteredPolicy(0, role)
	if err != nil {
		return nil, err
	}
	var perms []dto.PermissionInfo

	for _, p := range policies {
		perms = append(perms, dto.PermissionInfo{
			ID:       uuid.New().String(),
			Name:     p[1],
			Action:   p[2],
			Resource: p[1],
		})
	}

	return perms, nil
}
