package models

import (
	"time"

	"github.com/google/uuid"
)

type Permission struct {
	ID               uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	CompanyProfileID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uni_company_permission"`

	Name      string    `gorm:"type:varchar(255);not null;uniqueIndex:uni_company_permission"`
	Action    string    `gorm:"type:varchar(100);not null"`
	Resource  string    `gorm:"type:varchar(100);not null"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
