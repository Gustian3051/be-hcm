package models

import (
	"time"

	"github.com/google/uuid"
)

type LeaveBalance struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	CompanyProfileID uuid.UUID `gorm:"type:uuid;not null" json:"companyProfileId"`
	EmployeeID       uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uniq_employee_year" json:"employeeId"`

	Year int `gorm:"not null;uniqueIndex:uniq_employee_year" json:"year"`

	MaxQuantity int `gorm:"not null;" json:"maxQuantity"`
	Used        int `gorm:"not null;default:0" json:"used"`

	CompanyProfile *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`
	Employee       *Employee       `gorm:"foreignKey:EmployeeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"employee,omitempty"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
