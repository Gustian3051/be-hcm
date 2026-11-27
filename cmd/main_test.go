package main

import (
	"testing"
	"time"

	"humadify/internal/models"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func newLeaveBalanceDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database pool: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })

	if err := db.Exec(`CREATE TABLE leave_balances (
		id text primary key, company_profile_id text, employee_id text, year integer,
		max_quantity integer, used integer default 0, created_at datetime, updated_at datetime,
		unique (employee_id, year))`).Error; err != nil {
		t.Fatalf("create table: %v", err)
	}
	return db
}

func addBalance(t *testing.T, db *gorm.DB, employeeID uuid.UUID, year, maxQuantity, used int) {
	t.Helper()
	balance := models.LeaveBalance{
		ID: uuid.New(), CompanyProfileID: uuid.New(), EmployeeID: employeeID,
		Year: year, MaxQuantity: maxQuantity, Used: used,
	}
	if err := db.Create(&balance).Error; err != nil {
		t.Fatalf("create balance: %v", err)
	}
}

func balancesOf(t *testing.T, db *gorm.DB, employeeID uuid.UUID) []models.LeaveBalance {
	t.Helper()
	var balances []models.LeaveBalance
	if err := db.Where("employee_id = ?", employeeID).Order("year").Find(&balances).Error; err != nil {
		t.Fatalf("read balances: %v", err)
	}
	return balances
}

func assertBalance(t *testing.T, got models.LeaveBalance, year, maxQuantity, used int) {
	t.Helper()
	if got.Year != year || got.MaxQuantity != maxQuantity || got.Used != used {
		t.Fatalf("balance = {year %d max %d used %d}, want {year %d max %d used %d}",
			got.Year, got.MaxQuantity, got.Used, year, maxQuantity, used)
	}
}

func TestRolloverKeepsUsageWithinTheSameYear(t *testing.T) {
	db := newLeaveBalanceDB(t)
	employeeID := uuid.New()
	addBalance(t, db, employeeID, 2026, 12, 5)

	if err := rolloverLeaveBalances(db, time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("rollover: %v", err)
	}

	balances := balancesOf(t, db, employeeID)
	if len(balances) != 1 {
		t.Fatalf("balances = %d, want 1", len(balances))
	}
	assertBalance(t, balances[0], 2026, 12, 5)
}

func TestRolloverCreatesNewYearAndKeepsHistory(t *testing.T) {
	db := newLeaveBalanceDB(t)
	employeeID, alreadyCurrent := uuid.New(), uuid.New()
	addBalance(t, db, employeeID, 2025, 10, 3)
	addBalance(t, db, employeeID, 2026, 15, 7)
	addBalance(t, db, alreadyCurrent, 2026, 12, 4)
	addBalance(t, db, alreadyCurrent, 2027, 12, 2)
	newYear := time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)

	// Running twice must not change anything the second time.
	for range 2 {
		if err := rolloverLeaveBalances(db, newYear); err != nil {
			t.Fatalf("rollover: %v", err)
		}
	}

	balances := balancesOf(t, db, employeeID)
	if len(balances) != 3 {
		t.Fatalf("balances = %d, want 3", len(balances))
	}
	assertBalance(t, balances[0], 2025, 10, 3)
	assertBalance(t, balances[1], 2026, 15, 7)
	assertBalance(t, balances[2], 2027, 15, 0)

	current := balancesOf(t, db, alreadyCurrent)
	if len(current) != 2 {
		t.Fatalf("balances = %d, want 2", len(current))
	}
	assertBalance(t, current[1], 2027, 12, 2)
}

func TestSchedulerCatchesUpOnStartup(t *testing.T) {
	db := newLeaveBalanceDB(t)
	employeeID := uuid.New()
	thisYear := time.Now().In(time.UTC).Year()
	addBalance(t, db, employeeID, thisYear-1, 12, 6)

	scheduler, err := startLeaveBalanceScheduler(db, time.UTC)
	if err != nil {
		t.Fatalf("start scheduler: %v", err)
	}
	t.Cleanup(func() { scheduler.Stop() })

	balances := balancesOf(t, db, employeeID)
	if len(balances) != 2 {
		t.Fatalf("balances = %d, want 2", len(balances))
	}
	assertBalance(t, balances[1], thisYear, 12, 0)
}

func TestBackfillCreatesMissingBalancesOnce(t *testing.T) {
	db := newLeaveBalanceDB(t)
	if err := db.Exec("CREATE TABLE employees (id text, company_profile_id text)").Error; err != nil {
		t.Fatal(err)
	}
	missing, existing := uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{missing, existing} {
		db.Exec("INSERT INTO employees VALUES (?, ?)", id.String(), uuid.NewString())
	}
	addBalance(t, db, existing, 2027, 20, 4)

	for range 2 {
		if err := backfillLeaveBalances(db, time.Date(2027, time.March, 1, 0, 0, 0, 0, time.UTC)); err != nil {
			t.Fatalf("backfill: %v", err)
		}
	}

	created := balancesOf(t, db, missing)
	if len(created) != 1 || len(balancesOf(t, db, existing)) != 1 {
		t.Fatalf("balances = %+v", created)
	}
	assertBalance(t, created[0], 2027, 12, 0)
}
