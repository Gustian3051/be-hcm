package database

import (
	"fmt"

	"humadify/internal/models"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("database is nil")
	}

	if err := db.AutoMigrate(
		&models.User{},
		&models.CompanyProfile{},
		&models.File{},
		&models.Package{},
		&models.CompanyPackageHistory{},
		&models.Role{},
		&models.Permission{},
		&models.RolePermission{},
		&models.CasbinRule{},
		&models.Department{},
		&models.Position{},
		&models.Shift{},
		&models.WorkDay{},
		&models.ShiftWorkDay{},
		&models.AttendanceRule{},
		&models.RollingShiftRule{},
		&models.RollingShiftPattern{},
		&models.Employee{},
		&models.ShiftAssignment{},
		&models.WorkPlan{},
		&models.WorkTask{},
		&models.WorkPlanDepartment{},
		&models.WorkTaskAssignees{},
		&models.LeaveBalance{},
		&models.WorkLeave{},
		&models.Attendance{},
		&models.JobVacancy{},
		&models.Applicant{},
		&models.LogAction{},
	); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	return nil
}
