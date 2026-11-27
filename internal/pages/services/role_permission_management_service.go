package services

import (
	"context"
	"errors"
	"fmt"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"strings"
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
	Enforcer *casbin.SyncedEnforcer
}

func NewRoleAndPermissionService(db *gorm.DB, enforcer *casbin.SyncedEnforcer) RolePermissionServiceInterface {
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

// requestedPermissions loads the permissions named in a role request.
func requestedPermissions(tx *gorm.DB, companyProfileID uuid.UUID, ids []string) ([]models.Permission, error) {
	unique := make(map[uuid.UUID]bool, len(ids))
	var permissionIDs []uuid.UUID
	for _, value := range ids {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, fmt.Errorf("invalid permission ID: %s", value)
		}
		if !unique[id] {
			unique[id] = true
			permissionIDs = append(permissionIDs, id)
		}
	}

	var permissions []models.Permission
	if err := tx.Where("id IN ? AND company_profile_id = ?", permissionIDs, companyProfileID).
		Find(&permissions).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch permissions: %w", err)
	}
	if len(permissions) != len(permissionIDs) {
		return nil, fmt.Errorf("one or more permissions are invalid for this company")
	}
	return permissions, nil
}

// requireFreeRoleName rejects the reserved and already used role names.
func requireFreeRoleName(tx *gorm.DB, companyProfileID, roleID uuid.UUID, name string) error {
	if isAdminRoleName(name) {
		return fmt.Errorf("%w: the name is reserved", ErrProtectedRole)
	}
	var count int64
	if err := tx.Model(&models.Role{}).
		Where("company_profile_id = ? AND LOWER(name) = LOWER(?) AND id <> ?", companyProfileID, name, roleID).
		Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check role name: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("role with the same name already exists")
	}
	return nil
}

func rolePayload(role models.Role, permissions []models.Permission) *dto.RolePermissionPayload {
	infos := make([]dto.PermissionInfo, 0, len(permissions))
	for _, p := range permissions {
		infos = append(infos, dto.PermissionInfo{
			ID:       p.ID.String(),
			Name:     p.Name,
			Action:   p.Action,
			Resource: p.Resource,
		})
	}
	return &dto.RolePermissionPayload{
		ID:          role.ID.String(),
		Name:        role.Name,
		Description: role.Description,
		Permissions: infos,
	}
}

func (s *RoleAndPermissionService) CreateRoleWithPermission(userID, companyProfileID uuid.UUID, req dto.RolePermissionRequest, ipAddress string) (*dto.RolePermissionPayload, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, fmt.Errorf("role name is required")
	}
	if len(req.PermissionsIDs) == 0 {
		return nil, fmt.Errorf("at least one permission is required")
	}

	var resp *dto.RolePermissionPayload
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		role := models.Role{
			ID:               uuid.New(),
			Name:             req.Name,
			Description:      req.Description,
			CompanyProfileID: companyProfileID,
			CreatedAt:        time.Now(),
		}
		if err := requireFreeRoleName(tx, companyProfileID, role.ID, role.Name); err != nil {
			return err
		}
		permissions, err := requestedPermissions(tx, companyProfileID, req.PermissionsIDs)
		if err != nil {
			return err
		}
		if err := requireGrants(tx, userID, companyProfileID, permissions); err != nil {
			return err
		}

		if err := tx.Create(&role).Error; err != nil {
			return fmt.Errorf("failed to create role: %w", err)
		}
		resp = rolePayload(role, permissions)
		if err := tx.Model(&role).Association("Permissions").Replace(permissions); err != nil {
			return fmt.Errorf("failed to assign permissions: %w", err)
		}
		if err := utils.LogAction(tx, userID, companyProfileID, "create role with permissions", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	syncPolicies(s.DB, s.Enforcer, companyProfileID)
	return resp, nil
}

func (s *RoleAndPermissionService) UpdateRoleWithPermission(userID, companyProfileID, roleID uuid.UUID, req dto.RolePermissionRequest, ipAddress string) (*dto.RolePermissionPayload, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, fmt.Errorf("role name is required")
	}
	if len(req.PermissionsIDs) == 0 {
		return nil, fmt.Errorf("at least one permission is required")
	}

	var resp *dto.RolePermissionPayload
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var role models.Role
		if err := tx.Where("id = ? AND company_profile_id = ?", roleID, companyProfileID).
			First(&role).Error; err != nil {
			return fmt.Errorf("role not found: %w", err)
		}
		if isAdminRoleName(role.Name) {
			return ErrProtectedRole
		}
		if err := requireFreeRoleName(tx, companyProfileID, role.ID, req.Name); err != nil {
			return err
		}

		_, current, err := roleWithPermissions(tx, role.ID, companyProfileID)
		if err != nil {
			return err
		}
		permissions, err := requestedPermissions(tx, companyProfileID, req.PermissionsIDs)
		if err != nil {
			return err
		}
		// Both the role being edited and the new permissions must be within reach.
		if err := requireGrants(tx, userID, companyProfileID, append(current, permissions...)); err != nil {
			return err
		}

		role.Name = req.Name
		role.Description = req.Description
		role.UpdatedAt = time.Now()
		if err := tx.Save(&role).Error; err != nil {
			return fmt.Errorf("failed to update role: %w", err)
		}
		resp = rolePayload(role, permissions)
		if err := tx.Model(&role).Association("Permissions").Replace(permissions); err != nil {
			return fmt.Errorf("failed to assign permissions to role: %w", err)
		}
		if err := utils.LogAction(tx, userID, companyProfileID, "update role with permissions", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	syncPolicies(s.DB, s.Enforcer, companyProfileID)
	return resp, nil
}

func (s *RoleAndPermissionService) DeleteRoleWithPermission(userID, companyProfileID, roleID uuid.UUID, ipAddress string) error {
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var role models.Role
		if err := tx.Where("id = ? AND company_profile_id = ?", roleID, companyProfileID).
			First(&role).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("role not found or does not belong to this company")
			}
			return fmt.Errorf("failed to fetch role: %w", err)
		}
		if isAdminRoleName(role.Name) {
			return ErrProtectedRole
		}
		_, current, err := roleWithPermissions(tx, role.ID, companyProfileID)
		if err != nil {
			return err
		}
		if err := requireGrants(tx, userID, companyProfileID, current); err != nil {
			return err
		}

		var members int64
		if err := tx.Model(&models.Employee{}).Where("role_id = ?", role.ID).Count(&members).Error; err != nil {
			return fmt.Errorf("failed to check role members: %w", err)
		}
		if members > 0 {
			return ErrRoleInUse
		}

		if err := tx.Model(&role).Association("Permissions").Clear(); err != nil {
			return fmt.Errorf("failed to clear role permissions: %w", err)
		}
		if err := tx.Delete(&role).Error; err != nil {
			return fmt.Errorf("failed to delete role: %w", err)
		}
		if err := utils.LogAction(tx, userID, companyProfileID, "delete role with permissions", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	syncPolicies(s.DB, s.Enforcer, companyProfileID)
	return nil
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
