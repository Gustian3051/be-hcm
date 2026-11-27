package services

import (
	"fmt"

	"humadify/internal/dto"
	"humadify/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// companyIDs parses the IDs and requires that every one belongs to the company.
func companyIDs(tx *gorm.DB, model any, values []string, companyID uuid.UUID, name string) ([]uuid.UUID, error) {
	seen := make(map[uuid.UUID]bool, len(values))
	var ids []uuid.UUID
	for _, value := range values {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, invalidInput("invalid %s ID", name)
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	var count int64
	if err := tx.Model(model).Where("id IN ? AND company_profile_id = ?", ids, companyID).Count(&count).Error; err != nil {
		return nil, fmt.Errorf("check %s: %w", name, err)
	}
	if int(count) != len(ids) {
		return nil, invalidInput("%s not found", name)
	}
	return ids, nil
}

// validateRollingRule checks the rule and returns the department it applies to.
func validateRollingRule(tx *gorm.DB, companyID uuid.UUID, req dto.RollingShiftRuleRequest) (*uuid.UUID, error) {
	switch models.RollingPeriod(req.Period) {
	case models.RollingWeekly, models.RollingBiWeekly, models.RollingMonthly:
	case models.RollingCustom:
		if req.CustomPeriodDays == nil || *req.CustomPeriodDays < 1 {
			return nil, invalidInput("customPeriodDays is required for a custom period")
		}
	default:
		return nil, invalidInput("unknown period %q", req.Period)
	}

	orders := make(map[int]bool, len(req.Patterns))
	var shiftIDs []string
	for _, pattern := range req.Patterns {
		if orders[pattern.Order] {
			return nil, invalidInput("pattern order %d is used twice", pattern.Order)
		}
		orders[pattern.Order] = true
		if pattern.ShiftID != nil && *pattern.ShiftID != "" {
			shiftIDs = append(shiftIDs, *pattern.ShiftID)
		}
	}
	if _, err := companyIDs(tx, &models.Shift{}, shiftIDs, companyID, "shift"); err != nil {
		return nil, err
	}

	departments, err := companyIDs(tx, &models.Department{}, req.DepartmentIDs, companyID, "department")
	if err != nil || len(departments) == 0 {
		return nil, err
	}
	// The model stores one department.
	return &departments[0], nil
}

// storedRuleInfo builds the response from what was saved.
func storedRuleInfo(tx *gorm.DB, ruleID uuid.UUID) (*models.RollingShiftRule, []dto.RollingShiftPatternInfo, []dto.DepartmentInfo, error) {
	var rule models.RollingShiftRule
	if err := tx.Preload("Department").
		Preload("Patterns", func(db *gorm.DB) *gorm.DB { return db.Order(`"order"`) }).
		First(&rule, "id = ?", ruleID).Error; err != nil {
		return nil, nil, nil, fmt.Errorf("reload rolling shift rule: %w", err)
	}
	var patterns []dto.RollingShiftPatternInfo
	for _, pattern := range rule.Patterns {
		shiftID := ""
		if pattern.ShiftID != nil {
			shiftID = pattern.ShiftID.String()
		}
		patterns = append(patterns, dto.RollingShiftPatternInfo{
			ID: pattern.ID.String(), Order: pattern.Order, ShiftID: shiftID, ShiftName: pattern.ShiftName,
			CreatedAt: dateText(pattern.CreatedAt), UpdatedAt: dateText(pattern.UpdatedAt),
		})
	}
	var departments []dto.DepartmentInfo
	if rule.Department != nil {
		departments = append(departments, dto.DepartmentInfo{ID: rule.Department.ID.String(), Name: rule.Department.Name})
	}
	return &rule, patterns, departments, nil
}
