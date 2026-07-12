package models

import (
	"time"

	"github.com/google/uuid"
)

type CompanyPackageHistory struct {
	ID               uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyProfileID uuid.UUID       `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	CompanyProfile   *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`
	PackageID        uuid.UUID       `gorm:"type:uuid;not null;index" json:"packageId"`
	Package          *Package        `gorm:"foreignKey:PackageID" json:"package"`

	IsActive  bool       `gorm:"default:true" json:"isActive"`
	StartDate time.Time  `gorm:"not null" json:"startDate"`
	EndDate   *time.Time `json:"endDate"`
	IsTrial   bool       `gorm:"default:true" json:"isTrial"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
}
