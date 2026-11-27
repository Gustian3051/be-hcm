package database

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestMigrateIndexes(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })

	exec := func(query string) error { return db.Exec(query).Error }
	must := func(query string) {
		t.Helper()
		if err := exec(query); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	must("CREATE TABLE departments (id text, company_profile_id text, name text)")
	must("CREATE TABLE employees (id text, company_profile_id text, ktp_number text, npwp_number text, id_card_number text)")
	must("CREATE TABLE attendances (employee_id text, shift_id text, date text)")
	must("CREATE TABLE shift_assignments (employee_id text, shift_id text, is_active boolean)")
	must("CREATE UNIQUE INDEX uniq_department_company ON departments (name)")
	must("CREATE UNIQUE INDEX uni_idcard_company ON employees (id_card_number)")
	must("INSERT INTO employees VALUES ('1', 'a', '', '', '')")
	must("INSERT INTO employees VALUES ('2', 'a', NULL, NULL, 'X')")

	for range 2 { // must be repeatable
		if err := MigrateIndexes(db); err != nil {
			t.Fatalf("migrate indexes: %v", err)
		}
	}

	must("INSERT INTO departments VALUES ('1', 'a', 'HR')")
	must("INSERT INTO departments VALUES ('2', 'b', 'HR')")
	if exec("INSERT INTO departments VALUES ('3', 'a', 'HR')") == nil {
		t.Fatal("duplicate department inside one company accepted")
	}
	must("INSERT INTO employees VALUES ('3', 'b', NULL, NULL, 'X')")
	if exec("INSERT INTO employees VALUES ('4', 'a', NULL, NULL, 'X')") == nil {
		t.Fatal("duplicate ID card inside one company accepted")
	}
	var empty int64
	db.Table("employees").Where("id_card_number = ''").Count(&empty)
	if empty != 0 {
		t.Fatal("empty identity numbers were not normalized")
	}
	must("INSERT INTO attendances VALUES ('e', 's', '2027-03-01')")
	if exec("INSERT INTO attendances VALUES ('e', 's', '2027-03-01')") == nil {
		t.Fatal("double attendance accepted")
	}
	must("INSERT INTO shift_assignments VALUES ('e', 's1', true)")
	must("INSERT INTO shift_assignments VALUES ('e', 's0', false)")
	if exec("INSERT INTO shift_assignments VALUES ('e', 's2', true)") == nil {
		t.Fatal("two active assignments accepted")
	}
}
