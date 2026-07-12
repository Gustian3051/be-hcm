package models

import (
	"time"

	"github.com/google/uuid"
)

type RollingPeriod string

const (
	RollingWeekly   RollingPeriod = "weekly"
	RollingBiWeekly RollingPeriod = "bi_weekly"
	RollingMonthly  RollingPeriod = "monthly"
	RollingCustom   RollingPeriod = "custom"
)

type RollingShiftRule struct {
	ID               uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyProfileID uuid.UUID       `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	CompanyProfile   *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`

	DepartmentID *uuid.UUID  `gorm:"type:uuid;index" json:"departmentId,omitempty"` // bisa nullable jika ingin berlaku untuk semua departemen
	Department   *Department `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`

	Period RollingPeriod `gorm:"type:varchar(20);not null" json:"period"`

	CustomPeriodDays *int `gorm:"type:int" json:"customPeriodDays,omitempty"`

	StartDate time.Time `gorm:"type:date;not null" json:"startDate"`

	Patterns []RollingShiftPattern `gorm:"foreignKey:RuleID;constraint:OnDelete:CASCADE" json:"patterns"`
}

type RollingShiftPattern struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	CompanyProfileID uuid.UUID       `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	CompanyProfile   *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`

	RuleID uuid.UUID         `gorm:"type:uuid;not null;index" json:"ruleId"`
	Rule   *RollingShiftRule `gorm:"foreignKey:RuleID" json:"rule,omitempty"`

	Order int `gorm:"not null" json:"order"`

	ShiftID   *uuid.UUID `gorm:"type:uuid" json:"shiftId,omitempty"`
	Shift     *Shift     `gorm:"foreignKey:ShiftID" json:"shift,omitempty"`
	ShiftName string     `gorm:"type:varchar(100);not null" json:"shiftName"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
