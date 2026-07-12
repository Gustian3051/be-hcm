package dto

import "time"

type RollingShiftPatternRequest struct {
	ShiftID   *string `json:"shiftId,omitempty"` // pilih shift dari daftar
	ShiftName string  `json:"shiftName"`         // fallback nama shift jika tidak memilih shift
	Order     int     `json:"order" binding:"required"`
}

type RollingShiftRuleRequest struct {
	Period           string                       `json:"period" binding:"required"` // "weekly", "bi_weekly", "monthly", "custom"
	CustomPeriodDays *int                         `json:"customPeriodDays,omitempty"`
	StartDate        time.Time                    `json:"startDate" binding:"required"`
	DepartmentIDs    []string                     `json:"departmentIds,omitempty"` // jika kosong → berlaku ke semua departemen
	Patterns         []RollingShiftPatternRequest `json:"patterns" binding:"required,dive,required"`
}

type RollingShiftPatternInfo struct {
	ID        string `json:"id"`
	Order     int    `json:"order"`
	ShiftID   string `json:"shiftId,omitempty"`
	ShiftName string `json:"shiftName"`

	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type RollingShiftRuleInfo struct {
	ID           string                    `json:"id"`
	Period       string                    `json:"period"`
	CustomPeriod *int                      `json:"customPeriodDays,omitempty"`
	StartDate    string                    `json:"startDate"`
	Departments  []DepartmentInfo          `json:"departments,omitempty"` // info departemen yang diterapkan
	Patterns     []RollingShiftPatternInfo `json:"patterns"`

	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type DepartmentInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
