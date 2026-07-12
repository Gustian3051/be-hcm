package services

import (
	"context"
	"errors"
	"fmt"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"log"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RolePermissionServiceInterface interface {
	GetPermissionsForUser(ctx context.Context, user *models.User) ([]dto.PermissionInfo, error)

	CreateRoleWithPermission(userID, companyProfileID uuid.UUID, req dto.RolePermissionRequest, ipAddress string) (*dto.RolePermissionPayload, error)
	UpdateRoleWithPermission(userID, companyProfileID, roleID uuid.UUID, req dto.RolePermissionRequest, ipAddress string) (*dto.RolePermissionPayload, error)
	DeleteRoleWithPermission(userID, companyProfileID, roleID uuid.UUID, ipAddress string) error

	DetailRoleAndPermission(ctx context.Context, companyProfileID, roleID uuid.UUID) (*dto.RolePermissionPayload, error)
	DataRoleAndPermission(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataRoleAndPermission, error)
	DataPermission(ctx context.Context, companyProfileID uuid.UUID) ([]dto.PermissionGroup, error)
}

type RoleAndPermissionService struct {
	DB       *gorm.DB
	Enforcer *casbin.Enforcer
}

func NewRoleAndPermissionService(db *gorm.DB, enforcer *casbin.Enforcer) RolePermissionServiceInterface {
	return &RoleAndPermissionService{
		DB:       db,
		Enforcer: enforcer,
	}
}

func (s *RoleAndPermissionService) GetPermissionsForUser(ctx context.Context, user *models.User) ([]dto.PermissionInfo, error) {
	if user == nil || len(user.Employees) == 0 {
		return []dto.PermissionInfo{}, nil
	}

	emp := user.Employees[0]
	if emp.RoleID == uuid.Nil {
		return []dto.PermissionInfo{}, nil
	}

	companyID := emp.CompanyProfileID

	var role models.Role
	if err := s.DB.WithContext(ctx).
		Preload("Permissions").
		Where("id = ? AND company_profile_id = ?", emp.RoleID, companyID).
		First(&role).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return []dto.PermissionInfo{}, nil
		}
		return nil, fmt.Errorf("gagal mengambil data role: %w", err)
	}

	perms := make([]dto.PermissionInfo, 0, len(role.Permissions))

	for _, p := range role.Permissions {
		perms = append(perms, dto.PermissionInfo{
			ID:       p.ID.String(),
			Name:     p.Name,
			Action:   p.Action,
			Resource: p.Resource,
		})
	}

	return perms, nil
}

func (s *RoleAndPermissionService) CreateRoleWithPermission(userID, companyProfileID uuid.UUID, req dto.RolePermissionRequest, ipAddress string) (*dto.RolePermissionPayload, error) {

	if req.Name == "" {
		return nil, fmt.Errorf("role name is required")
	}
	if len(req.PermissionsIDs) == 0 {
		return nil, fmt.Errorf("at least one permission is required")
	}

	var resp *dto.RolePermissionPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		var existing []models.Role
		if err := tx.Where("company_profile_id = ?", companyProfileID).Find(&existing).Error; err != nil {
			return fmt.Errorf("failed to fetch existing roles: %w", err)
		}
		for _, r := range existing {
			if r.Name == req.Name {
				return fmt.Errorf("role with the same name already exists")
			}
		}

		role := &models.Role{
			ID:               uuid.New(),
			Name:             req.Name,
			Description:      req.Description,
			CompanyProfileID: companyProfileID,
			CreatedAt:        time.Now(),
		}

		if err := tx.Create(role).Error; err != nil {
			return fmt.Errorf("failed to create role: %w", err)
		}

		var permissionUUIDs []uuid.UUID
		for _, idStr := range req.PermissionsIDs {
			pid, err := uuid.Parse(idStr)
			if err != nil {
				return fmt.Errorf("invalid permission ID: %s", idStr)
			}
			permissionUUIDs = append(permissionUUIDs, pid)
		}

		var permissions []models.Permission
		if err := tx.Where("id IN ? AND company_profile_id = ?", permissionUUIDs, companyProfileID).
			Find(&permissions).Error; err != nil {

			return fmt.Errorf("failed to fetch permissions: %w", err)
		}

		if len(permissions) != len(permissionUUIDs) {
			return fmt.Errorf("one or more permissions are invalid for this company")
		}

		if err := tx.Model(role).Association("Permissions").Replace(permissions); err != nil {
			return fmt.Errorf("failed to assign permissions: %w", err)
		}

		roleKey := fmt.Sprintf("role:%s_%s", role.Name, companyProfileID)
		domain := fmt.Sprintf("company:%s", companyProfileID)

		for _, permission := range permissions {
			if _, err := s.Enforcer.AddPolicy(roleKey, domain, permission.Resource, permission.Action); err != nil {
				return fmt.Errorf("add policy for role %s: %w", roleKey, err)
			}
		}
		if err := s.Enforcer.SavePolicy(); err != nil {
			return fmt.Errorf("save role policies: %w", err)
		}

		if err := utils.LogAction(tx, userID, companyProfileID, "create role with permissions", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var permInfos []dto.PermissionInfo
		for _, p := range permissions {
			permInfos = append(permInfos, dto.PermissionInfo{
				ID:       p.ID.String(),
				Name:     p.Name,
				Action:   p.Action,
				Resource: p.Resource,
			})
		}

		resp = &dto.RolePermissionPayload{
			ID:          role.ID.String(),
			Name:        role.Name,
			Description: role.Description,
			Permissions: permInfos,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *RoleAndPermissionService) UpdateRoleWithPermission(userID, companyProfileID, roleID uuid.UUID, req dto.RolePermissionRequest, ipAddress string) (*dto.RolePermissionPayload, error) {

	if req.Name == "" {
		return nil, fmt.Errorf("role name is required")
	}
	if len(req.PermissionsIDs) == 0 {
		return nil, fmt.Errorf("at least one permission is required")
	}

	var resp *dto.RolePermissionPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		// ================================
		// 🔍 1. Ambil role
		// ================================
		var role models.Role
		if err := tx.Where("id = ? AND company_profile_id = ?", roleID, companyProfileID).
			First(&role).Error; err != nil {
			return fmt.Errorf("role not found: %w", err)
		}

		// ================================
		// ✏️ 2. Update field role
		// ================================
		role.Name = req.Name
		role.Description = req.Description
		role.UpdatedAt = time.Now()

		if err := tx.Save(&role).Error; err != nil {
			return fmt.Errorf("failed to update role: %w", err)
		}

		// ================================
		// 🔍 3. Ambil permission dari DB
		// ================================
		var permissions []models.Permission

		for _, pidStr := range req.PermissionsIDs {
			pid, err := uuid.Parse(pidStr)
			if err != nil {
				return fmt.Errorf("invalid permission ID: %s", pidStr)
			}

			var perm models.Permission
			if err := tx.Where("id = ? AND company_profile_id = ?", pid, companyProfileID).
				First(&perm).Error; err != nil {
				return fmt.Errorf("permission not found: %s", pidStr)
			}

			permissions = append(permissions, perm)
		}

		if len(permissions) == 0 {
			return fmt.Errorf("at least one valid permission is required")
		}

		// ================================
		// 🔗 4. Replace permission role
		// ================================
		if err := tx.Model(&role).Association("Permissions").Replace(&permissions); err != nil {
			return fmt.Errorf("failed to assign permissions to role: %w", err)
		}

		// ================================
		// 🛡️ 5. Update Casbin Policy
		// ================================
		domain := fmt.Sprintf("company:%s", companyProfileID)
		roleKey := fmt.Sprintf("role:%s_%s", role.Name, companyProfileID)

		if _, err := s.Enforcer.RemoveFilteredPolicy(0, roleKey, domain); err != nil {
			return fmt.Errorf("remove old role policies: %w", err)
		}

		for _, permission := range permissions {
			if _, err := s.Enforcer.AddPolicy(roleKey, domain, permission.Resource, permission.Action); err != nil {
				return fmt.Errorf("add updated policy for role %s: %w", roleKey, err)
			}
		}

		if err := s.Enforcer.SavePolicy(); err != nil {
			return fmt.Errorf("save updated role policies: %w", err)
		}

		// ================================
		// 📝 6. Logging
		// ================================
		if err := utils.LogAction(tx, userID, companyProfileID, "update role with permissions", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		// ================================
		// 📦 7. Response
		var permInfos []dto.PermissionInfo
		for _, p := range permissions {
			permInfos = append(permInfos, dto.PermissionInfo{
				ID:       p.ID.String(),
				Name:     p.Name,
				Action:   p.Action,
				Resource: p.Resource,
			})
		}

		resp = &dto.RolePermissionPayload{
			ID:          role.ID.String(),
			Name:        role.Name,
			Description: role.Description,
			Permissions: permInfos,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *RoleAndPermissionService) DeleteRoleWithPermission(userID, companyProfileID, roleID uuid.UUID, ipAddress string) error {

	return s.DB.Transaction(func(tx *gorm.DB) error {

		// ================================
		// 1. Ambil role langsung dari DB
		// ================================
		var role models.Role
		if err := tx.Where("id = ? AND company_profile_id = ?", roleID, companyProfileID).
			First(&role).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("role not found or does not belong to this company")
			}
			return fmt.Errorf("failed to fetch role: %w", err)
		}

		// =============================================
		// 2. Hapus semua permission relasi (join table)
		// =============================================
		if err := tx.Model(&role).Association("Permissions").Clear(); err != nil {
			return fmt.Errorf("failed to clear role permissions: %w", err)
		}

		// =============================================
		// 3. Hapus policy dari Casbin
		// =============================================
		domain := fmt.Sprintf("company:%s", companyProfileID)
		roleKey := fmt.Sprintf("role:%s_%s", role.Name, companyProfileID)

		// hapus semua rule casbin berdasarkan roleKey
		if _, err := s.Enforcer.RemoveFilteredPolicy(0, roleKey, domain); err != nil {
			return fmt.Errorf("remove role policies: %w", err)
		}
		if err := s.Enforcer.SavePolicy(); err != nil {
			return fmt.Errorf("save policy removal: %w", err)
		}

		// =============================================
		// 4. Delete role langsung dengan GORM
		// =============================================
		if err := tx.Delete(&role).Error; err != nil {
			return fmt.Errorf("failed to delete role: %w", err)
		}

		// =============================================
		// 5. Logging (jika employee ditemukan)
		// =============================================
		var employee models.Employee
		if err := tx.Where(
			"user_id = ? AND company_profile_id = ?",
			userID, companyProfileID,
		).First(&employee).Error; err == nil {

			if err := utils.LogAction(tx, userID, companyProfileID,
				"delete role with permissions", ipAddress); err != nil {
				log.Printf("[WARN] Failed to log action: %v", err)
			}
		}

		return nil
	})
}

func (s *RoleAndPermissionService) DetailRoleAndPermission(
	ctx context.Context,
	companyProfileID, roleID uuid.UUID,
) (*dto.RolePermissionPayload, error) {

	var role models.Role

	// Ambil role langsung dari DB + preload permissions
	if err := s.DB.WithContext(ctx).
		Preload("Permissions").
		Where("id = ? AND company_profile_id = ?", roleID, companyProfileID).
		First(&role).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("role not found")
		}
		return nil, fmt.Errorf("failed to fetch role: %w", err)
	}

	permInfos := make([]dto.PermissionInfo, 0, len(role.Permissions))
	for _, perm := range role.Permissions {
		permInfos = append(permInfos, dto.PermissionInfo{
			ID:       perm.ID.String(),
			Name:     perm.Name,
			Action:   perm.Action,
			Resource: perm.Resource,
		})
	}

	return &dto.RolePermissionPayload{
		ID:          role.ID.String(),
		Name:        role.Name,
		Description: role.Description,
		Permissions: permInfos,
	}, nil
}

func (s *RoleAndPermissionService) DataRoleAndPermission(
	ctx context.Context,
	companyProfileID uuid.UUID,
) (*dto.DataRoleAndPermission, error) {

	var roles []models.Role

	// Ambil semua role + preload permissions
	if err := s.DB.WithContext(ctx).
		Preload("Permissions").
		Where("company_profile_id = ?", companyProfileID).
		Find(&roles).Error; err != nil {

		return nil, fmt.Errorf("failed to fetch roles: %w", err)
	}

	if len(roles) == 0 {
		return &dto.DataRoleAndPermission{
			Count: 0,
			Data:  []dto.RolePermissionPayload{},
		}, nil
	}

	rp := make([]dto.RolePermissionPayload, 0, len(roles))

	for _, r := range roles {
		permInfos := make([]dto.PermissionInfo, 0, len(r.Permissions))

		for _, p := range r.Permissions {
			permInfos = append(permInfos, dto.PermissionInfo{
				ID:       p.ID.String(),
				Name:     p.Name,
				Action:   p.Action,
				Resource: p.Resource,
			})
		}

		rp = append(rp, dto.RolePermissionPayload{
			ID:          r.ID.String(),
			Name:        r.Name,
			Description: r.Description,
			Permissions: permInfos,
		})
	}

	return &dto.DataRoleAndPermission{
		Count: len(rp),
		Data:  rp,
	}, nil
}

func (s *RoleAndPermissionService) DataPermission(ctx context.Context, companyProfileID uuid.UUID) ([]dto.PermissionGroup, error) {
	var permissions []models.Permission

	PermissionGroupMap := map[string]string{
		"dashboard":                  "Dashboard",
		"position-management":        "Position Management",
		"employee-management":        "Employee Management",
		"department-management":      "Department Management",
		"role-permission-management": "Role and Permission Management",
		"company-management":         "Company Management",
		"applicant-management":       "Applicant Management",
		"shift-management":           "Shift Management",
		"attendance-management":      "Attendance Management",
		"attendance":                 "Attendance",
		"work-leave-management":      "Work Leave Management",
		"work-leave":                 "Work Leave",
		"work-plan":                  "Work Plan and Work Task",
		"job-vacancy-management":     "Job Vacancy Management",
	}

	if err := s.DB.WithContext(ctx).
		Where("company_profile_id = ?", companyProfileID).
		Find(&permissions).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch permissions: %w", err)
	}

	grouped := make(map[string][]models.Permission)
	for _, p := range permissions {
		groupName := PermissionGroupMap[p.Resource]
		if groupName == "" {
			groupName = "Admin"
		}
		grouped[groupName] = append(grouped[groupName], p)
	}

	var result []dto.PermissionGroup
	for name, perms := range grouped {
		result = append(result, dto.PermissionGroup{
			GroupName:   name,
			Permissions: perms,
		})
	}

	return result, nil
}
