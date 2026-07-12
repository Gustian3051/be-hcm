package models

import (
	"time"

	"github.com/google/uuid"
)

type Attendance struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	EmployeeID uuid.UUID `gorm:"type:uuid;not null;index" json:"employeeId"`
	Employee   *Employee `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`

	ShiftID uuid.UUID `gorm:"type:uuid;not null;index" json:"shiftId"`
	Shift   *Shift    `gorm:"foreignKey:ShiftID" json:"shift,omitempty"`

	CompanyProfileID uuid.UUID       `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	CompanyProfile   *CompanyProfile `gorm:"foreignKey:CompanyProfileID" json:"companyProfile,omitempty"`

	AttendanceRuleID uuid.UUID       `gorm:"type:uuid;index" json:"attendanceRuleId"`
	AttendanceRule   *AttendanceRule `gorm:"foreignKey:AttendanceRuleID" json:"attendanceRule,omitempty"`
	Date             time.Time       `gorm:"type:date;not null;index" json:"date"`

	// CheckInTime
	CheckInTime   *time.Time `json:"checkInTime,omitempty"`
	StatusCheckIn string     `gorm:"type:varchar(100)" json:"statusCheckIn,omitempty"`
	CheckInNote   *string    `gorm:"type:text" json:"checkInNote,omitempty"`

	// CheckOutTime
	CheckOutTime     *time.Time     `json:"checkOutTime,omitempty"`
	WorkDurationTime *time.Duration `json:"workDurationTime,omitempty"`
	StatusCheckOut   string         `gorm:"type:varchar(100)" json:"statusCheckOut,omitempty"`
	CheckOutNote     *string        `gorm:"type:text" json:"checkOutNote,omitempty"`

	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
