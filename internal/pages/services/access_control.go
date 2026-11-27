package services

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// actorPermissions returns the permissions of the user performing a change.
func actorPermissions(tx *gorm.DB, userID, companyID uuid.UUID) ([]models.Permission, error) {
	var actor models.Employee
	if err := tx.Select("role_id").
		Where("user_id = ? AND company_profile_id = ?", userID, companyID).
		First(&actor).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPrivilegeEscalation
		}
		return nil, fmt.Errorf("load actor: %w", err)
	}
	_, permissions, err := roleWithPermissions(tx, actor.RoleID, companyID)
	return permissions, err
}

// roleWithPermissions returns a role of the company. A missing role has no
// permissions and is returned as a zero value.
func roleWithPermissions(tx *gorm.DB, roleID, companyID uuid.UUID) (models.Role, []models.Permission, error) {
	var role models.Role
	err := tx.Preload("Permissions").
		Where("id = ? AND company_profile_id = ?", roleID, companyID).
		First(&role).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Role{}, nil, nil
	}
	if err != nil {
		return models.Role{}, nil, fmt.Errorf("load role: %w", err)
	}
	return role, role.Permissions, nil
}

// requireGrants fails unless the actor holds every wanted permission, so nobody
// can hand out or take over more access than they have.
func requireGrants(tx *gorm.DB, actorUserID, companyID uuid.UUID, wanted []models.Permission) error {
	grants, err := actorPermissions(tx, actorUserID, companyID)
	if err != nil {
		return err
	}
	if !utils.GrantsCover(grants, wanted) {
		return ErrPrivilegeEscalation
	}
	return nil
}

func isAdminRoleName(name string) bool {
	return strings.EqualFold(strings.TrimSpace(name), utils.AdminRoleName)
}

// requireAnotherAdmin keeps a company from losing its last administrator.
func requireAnotherAdmin(tx *gorm.DB, companyID, adminRoleID, employeeID uuid.UUID) error {
	var others int64
	if err := tx.Model(&models.Employee{}).
		Where("company_profile_id = ? AND role_id = ? AND id <> ?", companyID, adminRoleID, employeeID).
		Count(&others).Error; err != nil {
		return fmt.Errorf("count administrators: %w", err)
	}
	if others == 0 {
		return fmt.Errorf("%w: the last administrator cannot be removed", ErrProtectedRole)
	}
	return nil
}

// syncPolicies applies committed changes to Casbin. The change is already stored,
// so a failure is only logged; the periodic sync repairs it.
func syncPolicies(db *gorm.DB, enforcer *casbin.SyncedEnforcer, companyID uuid.UUID) {
	if err := utils.SyncCompanyPolicies(db, enforcer, companyID); err != nil {
		log.Printf("[ERROR] sync authorization of company %s: %v", companyID, err)
	}
}

// requireGrantsForRole fails unless the actor holds everything the role grants.
func requireGrantsForRole(tx *gorm.DB, actorUserID, companyID, roleID uuid.UUID) error {
	_, permissions, err := roleWithPermissions(tx, roleID, companyID)
	if err != nil {
		return err
	}
	return requireGrants(tx, actorUserID, companyID, permissions)
}

// loadApprover returns the acting employee with role and position, if any.
func loadApprover(tx *gorm.DB, userID, companyID uuid.UUID) (*models.Employee, error) {
	var approver models.Employee
	if err := tx.Preload("Role").Preload("Position").
		Where("user_id = ? AND company_profile_id = ?", userID, companyID).
		First(&approver).Error; err != nil {
		return nil, fmt.Errorf("approver not found: %w", err)
	}
	return &approver, nil
}

func isAdminEmployee(employee *models.Employee) bool {
	return employee.Role != nil && isAdminRoleName(employee.Role.Name)
}
