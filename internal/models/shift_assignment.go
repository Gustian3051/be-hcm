package models

import (
	"time"

	"github.com/google/uuid"
)

type ShiftAssignment struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`

	EmployeeID       uuid.UUID `gorm:"type:uuid;index" json:"employeeId"`
	ShiftID          uuid.UUID `gorm:"type:uuid;index" json:"shiftId"`
	CompanyProfileID uuid.UUID `gorm:"type:uuid;index" json:"companyProfileId"`

	IsActive bool `gorm:"default:false" json:"isActive"`

	Employee       *Employee       `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	Shift          *Shift          `gorm:"foreignKey:ShiftID" json:"shift,omitempty"`
	CompanyProfile *CompanyProfile `gorm:"foreignKey:CompanyProfileID" json:"companyProfile,omitempty"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
