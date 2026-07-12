package models

import (
	"time"

	"github.com/google/uuid"
)

type Role struct {
	ID               uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyProfileID uuid.UUID       `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	CompanyProfile   *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`

	Name        string `gorm:"type:varchar(255);not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Permissions []Permission `gorm:"many2many:role_permissions;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Employees   []Employee   `gorm:"foreignKey:RoleID" json:"employees,omitempty"`
}
