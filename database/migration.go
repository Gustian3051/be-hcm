package database

import (
	"fmt"
	"log"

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
	restrictPackageDelete(db)
	return MigrateIndexes(db)
}

// restrictPackageDelete replaces the old cascading foreign key, which AutoMigrate
// leaves in place: deleting a package would have deleted its companies.
func restrictPackageDelete(db *gorm.DB) {
	if db.Dialector.Name() != "postgres" {
		return
	}
	const name = "fk_company_profiles_current_package"
	var cascading int64
	if err := db.Raw("SELECT COUNT(*) FROM pg_constraint WHERE conname = ? AND confdeltype = 'c'", name).Scan(&cascading).Error; err != nil {
		log.Printf("[ERROR] check constraint %s: %v", name, err)
		return
	}
	if cascading == 0 {
		return
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Migrator().DropConstraint(&models.CompanyProfile{}, name); err != nil {
			return err
		}
		return tx.Migrator().CreateConstraint(&models.CompanyProfile{}, "CurrentPackage")
	})
	if err != nil {
		log.Printf("[ERROR] replace constraint %s: %v", name, err)
	}
}
