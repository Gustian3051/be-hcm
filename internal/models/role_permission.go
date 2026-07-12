package models

import "github.com/google/uuid"

type RolePermission struct {
	RoleID       uuid.UUID `gorm:"type:uuid;not null" json:"roleId"`
	PermissionID uuid.UUID `gorm:"type:uuid;not null" json:"permissionId"`
}
