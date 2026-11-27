package config

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestInitCasbinLoadsModelFromRepository(t *testing.T) {
	// The application resolves the model path relative to the repository root.
	t.Chdir("..")

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open in-memory database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database pool: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	if _, err := InitCasbin(db); err != nil {
		t.Fatalf("InitCasbin() error = %v", err)
	}
}
