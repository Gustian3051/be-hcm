package utils

import (
	"fmt"
	"strings"
	"sync"

	"humadify/internal/models"

	"github.com/casbin/casbin/v2"
	casbinUtil "github.com/casbin/casbin/v2/util"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AdminRoleName is the role created for a company owner. It cannot be edited or
// deleted.
const AdminRoleName = "Admin"

// The database (roles, role_permissions, employees) is the source of truth for
// authorization. Casbin rules are derived from it by the functions below, which
// must run after a change has been committed.

// syncMutex keeps an older database snapshot from overwriting a newer one.
var syncMutex sync.Mutex

// SyncAllPolicies rebuilds the rules of every company. It runs at startup to
// repair rules that are missing or stale.
func SyncAllPolicies(db *gorm.DB, enforcer *casbin.SyncedEnforcer) error {
	var companyIDs []string
	if err := db.Model(&models.CompanyProfile{}).Pluck("id", &companyIDs).Error; err != nil {
		return fmt.Errorf("list companies: %w", err)
	}
	for _, value := range companyIDs {
		companyID, err := uuid.Parse(value)
		if err != nil {
			return fmt.Errorf("parse company ID %q: %w", value, err)
		}
		if err := SyncCompanyPolicies(db, enforcer, companyID); err != nil {
			return fmt.Errorf("sync company %s: %w", companyID, err)
		}
	}
	return nil
}

// SyncCompanyPolicies makes the Casbin rules of one company match the database.
// Only differences are applied, so unchanged access is never interrupted.
func SyncCompanyPolicies(db *gorm.DB, enforcer *casbin.SyncedEnforcer, companyID uuid.UUID) error {
	if enforcer == nil {
		return fmt.Errorf("authorization service is not initialized")
	}
	syncMutex.Lock()
	defer syncMutex.Unlock()

	var roles []models.Role
	if err := db.Preload("Permissions").Where("company_profile_id = ?", companyID).Find(&roles).Error; err != nil {
		return fmt.Errorf("load roles: %w", err)
	}
	var employees []models.Employee
	if err := db.Select("user_id", "role_id").Where("company_profile_id = ?", companyID).Find(&employees).Error; err != nil {
		return fmt.Errorf("load employees: %w", err)
	}

	domain := "company:" + companyID.String()
	roleKeys := make(map[uuid.UUID]string, len(roles))
	var policies, groupings [][]string
	for _, role := range roles {
		// Keyed by ID so that renaming a role cannot orphan or merge rules.
		roleKeys[role.ID] = "role:" + role.ID.String()
		for _, permission := range role.Permissions {
			policies = append(policies, []string{roleKeys[role.ID], domain, permission.Resource, permission.Action})
		}
	}
	for _, employee := range employees {
		roleKey, ok := roleKeys[employee.RoleID]
		if !ok || employee.UserID == uuid.Nil {
			continue
		}
		groupings = append(groupings, []string{"user:" + employee.UserID.String(), roleKey, domain})
	}

	currentPolicies, err := enforcer.GetFilteredPolicy(1, domain)
	if err != nil {
		return fmt.Errorf("read policies: %w", err)
	}
	currentGroupings, err := enforcer.GetFilteredGroupingPolicy(2, domain)
	if err != nil {
		return fmt.Errorf("read role assignments: %w", err)
	}

	addPolicies, removePolicies := diffRules(currentPolicies, policies)
	addGroupings, removeGroupings := diffRules(currentGroupings, groupings)

	for _, rule := range removeGroupings {
		if _, err := enforcer.RemoveGroupingPolicy(rule); err != nil {
			return fmt.Errorf("remove role assignment: %w", err)
		}
	}
	for _, rule := range removePolicies {
		if _, err := enforcer.RemovePolicy(rule); err != nil {
			return fmt.Errorf("remove policy: %w", err)
		}
	}
	for _, rule := range addPolicies {
		if _, err := enforcer.AddPolicy(rule); err != nil {
			return fmt.Errorf("add policy: %w", err)
		}
	}
	for _, rule := range addGroupings {
		if _, err := enforcer.AddGroupingPolicy(rule); err != nil {
			return fmt.Errorf("add role assignment: %w", err)
		}
	}
	return nil
}

func diffRules(current, desired [][]string) (add, remove [][]string) {
	key := func(rule []string) string { return strings.Join(rule, "\x00") }

	existing := make(map[string]bool, len(current))
	for _, rule := range current {
		existing[key(rule)] = true
	}
	wanted := make(map[string]bool, len(desired))
	for _, rule := range desired {
		k := key(rule)
		if !existing[k] && !wanted[k] {
			add = append(add, rule)
		}
		wanted[k] = true
	}
	for _, rule := range current {
		if !wanted[key(rule)] {
			remove = append(remove, rule)
		}
	}
	return add, remove
}

// GrantsCover reports whether every wanted permission is included in grants.
// A wildcard is only covered by a wildcard.
func GrantsCover(grants, wanted []models.Permission) bool {
	for _, target := range wanted {
		covered := false
		for _, grant := range grants {
			if casbinUtil.KeyMatch(target.Resource, grant.Resource) && casbinUtil.KeyMatch(target.Action, grant.Action) {
				covered = true
				break
			}
		}
		if !covered {
			return false
		}
	}
	return true
}
