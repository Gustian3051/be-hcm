package models

import (
	"time"

	"github.com/google/uuid"
)

type AttendanceRule struct {
	ID               uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyProfileID uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex" json:"companyProfileId"`
	CompanyProfile   *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`

	OfficeLatitude  *float64 `json:"officeLatitude,omitempty"`
	OfficeLongitude *float64 `json:"officeLongitude,omitempty"`
	RadiusMeters    int      `json:"radiusMeters"`

	MaxLateMinutes  int `json:"maxLateMinutes"`
	MaxLateCheckIn  int `json:"maxLateCheckIn"`
	MaxLateCheckOut int `json:"maxLateCheckOut"`

	// Timestamps
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
