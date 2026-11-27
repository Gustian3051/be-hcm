package config

import (
	"fmt"

	"github.com/casbin/casbin/v2"
	gormAdapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/gorm"
)

func InitCasbin(db *gorm.DB) (*casbin.SyncedEnforcer, error) {
	if db == nil {
		return nil, fmt.Errorf("database is nil")
	}

	adapter, err := gormAdapter.NewAdapterByDB(db)
	if err != nil {
		return nil, fmt.Errorf("initialize casbin adapter: %w", err)
	}

	enforcer, err := casbin.NewSyncedEnforcer("config/casbin_model.conf", adapter)
	if err != nil {
		return nil, fmt.Errorf("initialize casbin enforcer: %w", err)
	}
	if err := enforcer.LoadPolicy(); err != nil {
		return nil, fmt.Errorf("load casbin policy: %w", err)
	}
	return enforcer, nil
}
