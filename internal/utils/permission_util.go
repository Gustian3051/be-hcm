package utils

import (
	"fmt"
	"humadify/internal/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// func SeedAdminPermission(tx *gorm.DB, companyProfileID uuid.UUID) (*models.Permission, error) {
// 	adminPerm := models.Permission{
// 		ID:               uuid.New(),
// 		CompanyProfileID: companyProfileID,
// 		Name:             "all:all",
// 		Action:           "*",
// 		Resource:         "*",
// 		CreatedAt:        time.Now(),
// 		UpdatedAt:        time.Now(),
// 	}

// 	if err := tx.Clauses(clause.OnConflict{
// 		Columns:   []clause.Column{{Name: "company_profile_id"}, {Name: "name"}},
// 		DoNothing: true,
// 	}).Create(&adminPerm).Error; err != nil {
// 		return nil, fmt.Errorf("seed admin permission: %w", err)
// 	}

// 	return &adminPerm, nil
// }

func SeedAdminPermission(tx *gorm.DB, companyProfileID uuid.UUID) (*models.Permission, error) {
	adminPerm := models.Permission{
		ID:               uuid.New(),
		CompanyProfileID: companyProfileID,
		Name:             "all:all",
		Action:           "*",
		Resource:         "*",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "company_profile_id"}, {Name: "name"}},
		DoNothing: true,
	}).Create(&adminPerm).Error; err != nil {
		return nil, fmt.Errorf("seed admin permission: %w", err)
	}

	var existing models.Permission
	if err := tx.Where("company_profile_id = ? AND name = ?", companyProfileID, "all:all").
		First(&existing).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch admin permission: %w", err)
	}

	return &existing, nil
}

func SeedDefaultPermissions(tx *gorm.DB, companyProfileID uuid.UUID) error {
	defaults := []models.Permission{
		{ID: uuid.New(), Name: "dashboard:read", Action: "read", Resource: "dashboard", CompanyProfileID: companyProfileID},
		// Employee Management
		{ID: uuid.New(), Name: "employee-management:create", Action: "create", Resource: "employee-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "employee-management:read", Action: "read", Resource: "employee-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "employee-management:update", Action: "update", Resource: "employee-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "employee-management:delete", Action: "delete", Resource: "employee-management", CompanyProfileID: companyProfileID},
		// Department Management
		{ID: uuid.New(), Name: "department-management:create", Action: "create", Resource: "department-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "department-management:read", Action: "read", Resource: "department-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "department-management:update", Action: "update", Resource: "department-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "department-management:delete", Action: "delete", Resource: "department-management", CompanyProfileID: companyProfileID},
		// Position Management
		{ID: uuid.New(), Name: "position-management:create", Action: "create", Resource: "position-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "position-management:read", Action: "read", Resource: "position-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "position-management:update", Action: "update", Resource: "position-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "position-management:delete", Action: "delete", Resource: "position-management", CompanyProfileID: companyProfileID},
		// Role Permission Management
		{ID: uuid.New(), Name: "role-permission-management:create", Action: "create", Resource: "role-permission-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "role-permission-management:read", Action: "read", Resource: "role-permission-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "role-permission-management:update", Action: "update", Resource: "role-permission-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "role-permission-management:delete", Action: "delete", Resource: "role-permission-management", CompanyProfileID: companyProfileID},
		// Company Management
		{ID: uuid.New(), Name: "company-management:read", Action: "read", Resource: "company-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "company-management:create", Action: "create", Resource: "company-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "company-management:update", Action: "update", Resource: "company-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "company-management:delete", Action: "delete", Resource: "company-management", CompanyProfileID: companyProfileID},
		// Shift Management
		{ID: uuid.New(), Name: "shift-management:read", Action: "read", Resource: "shift-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "shift-management:create", Action: "create", Resource: "shift-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "shift-management:update", Action: "update", Resource: "shift-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "shift-management:delete", Action: "delete", Resource: "shift-management", CompanyProfileID: companyProfileID},
		// Attendance
		{ID: uuid.New(), Name: "attendance:read", Action: "read", Resource: "attendance", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "attendance:create", Action: "create", Resource: "attendance", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "attendance:delete", Action: "delete", Resource: "attendance", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "attendance:update", Action: "update", Resource: "attendance", CompanyProfileID: companyProfileID},
		// Attendance Management
		{ID: uuid.New(), Name: "attendance-management:read", Action: "read", Resource: "attendance-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "attendance-management:create", Action: "create", Resource: "attendance-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "attendance-management:delete", Action: "delete", Resource: "attendance-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "attendance-management:update", Action: "update", Resource: "attendance-management", CompanyProfileID: companyProfileID},
		// Work Leave
		{ID: uuid.New(), Name: "work-leave:read", Action: "read", Resource: "work-leave", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "work-leave:create", Action: "create", Resource: "work-leave", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "work-leave:delete", Action: "delete", Resource: "work-leave", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "work-leave:update", Action: "update", Resource: "work-leave", CompanyProfileID: companyProfileID},
		// Work Leave Management
		{ID: uuid.New(), Name: "work-leave-management:read", Action: "read", Resource: "work-leave-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "work-leave-management:create", Action: "create", Resource: "work-leave-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "work-leave-management:delete", Action: "delete", Resource: "work-leave-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "work-leave-management:update", Action: "update", Resource: "work-leave-management", CompanyProfileID: companyProfileID},
		// Work Plan
		{ID: uuid.New(), Name: "work-plan:read", Action: "read", Resource: "work-plan", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "work-plan:create", Action: "create", Resource: "work-plan", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "work-plan:delete", Action: "delete", Resource: "work-plan", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "work-plan:update", Action: "update", Resource: "work-plan", CompanyProfileID: companyProfileID},
		// Job Vacancy Management
		{ID: uuid.New(), Name: "job-vacancy-management:read", Action: "read", Resource: "job-vacancy-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "job-vacancy-management:create", Action: "create", Resource: "job-vacancy-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "job-vacancy-management:delete", Action: "delete", Resource: "job-vacancy-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "job-vacancy-management:update", Action: "update", Resource: "job-vacancy-management", CompanyProfileID: companyProfileID},
		// Applicant Management
		{ID: uuid.New(), Name: "applicant-management:read", Action: "read", Resource: "applicant-management", CompanyProfileID: companyProfileID},
		{ID: uuid.New(), Name: "applicant-management:update", Action: "update", Resource: "applicant-management", CompanyProfileID: companyProfileID},
		// Notification
		// {ID: uuid.New(), Name: "notification:read", Action: "read", Resource: "notification", CompanyProfileID: companyProfileID},
		// {ID: uuid.New(), Name: "notification:create", Action: "create", Resource: "notification", CompanyProfileID: companyProfileID},
		// {ID: uuid.New(), Name: "notification:delete", Action: "delete", Resource: "notification", CompanyProfileID: companyProfileID},
		// {ID: uuid.New(), Name: "notification:update", Action: "update", Resource: "notification", CompanyProfileID: companyProfileID},
	}

	for _, perm := range defaults {
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "company_profile_id"}, {Name: "name"}},
			DoNothing: true,
		}).Create(&perm).Error; err != nil {
			return fmt.Errorf("seed permission %s: %w", perm.Name, err)
		}
	}
	return nil
}

func SeedWorkDays(db *gorm.DB, companyProfileID uuid.UUID) error {

	// Cek apakah data sudah ada
	var count int64
	if err := db.Model(&models.WorkDay{}).
		Where("company_profile_id = ?", companyProfileID).
		Count(&count).Error; err != nil {

		return err
	}

	// Kalau sudah ada, skip
	if count > 0 {
		return nil
	}

	// List hari
	days := []string{
		"Senin",
		"Selasa",
		"Rabu",
		"Kamis",
		"Jumat",
		"Sabtu",
		"Minggu",
	}

	now := time.Now()

	var seeds []models.WorkDay
	for _, day := range days {
		seeds = append(seeds, models.WorkDay{
			ID:               uuid.New(),
			CompanyProfileID: companyProfileID,
			Name:             day,
			CreatedAt:        now,
			UpdatedAt:        now,
		})
	}

	// Insert batch
	if err := db.Create(&seeds).Error; err != nil {
		return err
	}

	return nil
}

func SyncDefaultPermissions(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("database is nil")
	}

	var companyIDs []uuid.UUID
	if err := db.Model(&models.CompanyProfile{}).Pluck("id", &companyIDs).Error; err != nil {
		return fmt.Errorf("list company profiles: %w", err)
	}

	for _, companyID := range companyIDs {
		if err := SeedDefaultPermissions(db, companyID); err != nil {
			return fmt.Errorf("sync default permissions for company %s: %w", companyID, err)
		}
	}
	return nil
}
