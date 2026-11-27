package dto

type AttendanceRuleRequest struct {
	OfficeLatitude  *float64 `json:"officeLatitude,omitempty" binding:"omitempty,min=-90,max=90"`
	OfficeLongitude *float64 `json:"officeLongitude,omitempty" binding:"omitempty,min=-180,max=180"`
	RadiusMeters    *int     `json:"radiusMeters" binding:"required,min=1"`
	MaxLateMinutes  *int     `json:"maxLateMinutes" binding:"required,min=0"`
	MaxLateCheckIn  *int     `json:"maxLateCheckIn" binding:"required,min=0"`
	MaxLateCheckOut *int     `json:"maxLateCheckOut" binding:"required,min=0"`
}

type AttendanceRuleInfo struct {
	ID              string   `json:"id"`
	OfficeLatitude  *float64 `json:"officeLatitude"`
	OfficeLongitude *float64 `json:"officeLongitude"`
	RadiusMeters    int      `json:"radiusMeters"`
	MaxLateMinutes  int      `json:"maxLateMinutes"`
	MaxLateCheckIn  int      `json:"maxLateCheckIn"`
	MaxLateCheckOut int      `json:"maxLateCheckOut"`
	CreatedAt       string   `json:"createdAt"`
	UpdatedAt       string   `json:"updatedAt"`
}
