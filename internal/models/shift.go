package models

import (
	"time"

	"github.com/google/uuid"
)

type Shift struct {
	ID               uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyProfileID uuid.UUID       `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	CompanyProfile   *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`

	ShiftName string `gorm:"type:varchar(255);not null" json:"shiftName"`

	WorkDays []WorkDay `gorm:"many2many:shift_work_days"`

	DateStart time.Time `gorm:"not null" json:"dateStart"`
	DateEnd   time.Time `gorm:"not null" json:"dateEnd"`

	ShiftStartTime time.Time `gorm:"not null" json:"shiftStartTime"`
	ShiftEndTime   time.Time `gorm:"not null" json:"shiftEndTime"`

	IsNightShift bool `gorm:"default:false" json:"isNightShift"`
	IsActive     bool `gorm:"default:true" json:"isActive"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	ShiftAssignments []ShiftAssignment `gorm:"foreignKey:ShiftID" json:"shiftAssignments,omitempty"`
}

type WorkDay struct {
	ID               uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyProfileID uuid.UUID       `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	CompanyProfile   *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`

	Name string `gorm:"type:varchar(100);not null" json:"name"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Shifts []Shift `gorm:"many2many:shift_work_days" json:"-"`
}

type ShiftWorkDay struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	ShiftID   uuid.UUID `gorm:"type:uuid;not null;index"`
	WorkDayID uuid.UUID `gorm:"type:uuid;not null;index"`
}
