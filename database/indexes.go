package database

import (
	"fmt"
	"log"

	"gorm.io/gorm"
)

// MigrateIndexes creates the indexes AutoMigrate cannot manage safely and drops
// the old ones that were unique across every company. It can run repeatedly.
func MigrateIndexes(db *gorm.DB) error {
	// These were declared on one column, so they applied to all tenants at once.
	for _, name := range []string{"uniq_department_company", "uni_ktp_company", "uni_npwp_company", "uni_idcard_company"} {
		if err := db.Exec("DROP INDEX IF EXISTS " + name).Error; err != nil {
			return fmt.Errorf("drop index %s: %w", name, err)
		}
	}
	for _, column := range []string{"ktp_number", "npwp_number", "id_card_number"} {
		if err := db.Exec(fmt.Sprintf("UPDATE employees SET %s = NULL WHERE %s = ''", column, column)).Error; err != nil {
			return fmt.Errorf("normalize %s: %w", column, err)
		}
	}

	indexes := []struct{ name, definition string }{
		{"uniq_departments_company_name", "departments (company_profile_id, name)"},
		{"uniq_employees_company_ktp", "employees (company_profile_id, ktp_number)"},
		{"uniq_employees_company_npwp", "employees (company_profile_id, npwp_number)"},
		{"uniq_employees_company_idcard", "employees (company_profile_id, id_card_number)"},
		{"uniq_attendance_per_day", "attendances (employee_id, shift_id, date)"},
		{"uniq_active_shift_assignment", "shift_assignments (employee_id) WHERE is_active"},
	}
	for _, index := range indexes {
		query := fmt.Sprintf("CREATE UNIQUE INDEX IF NOT EXISTS %s ON %s", index.name, index.definition)
		if err := db.Exec(query).Error; err != nil {
			// Existing duplicate rows must not stop the server; they need cleanup.
			log.Printf("[ERROR] index %s not created, remove duplicate rows and restart: %v", index.name, err)
		}
	}
	return nil
}
