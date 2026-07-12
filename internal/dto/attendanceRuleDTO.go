package dto

type AttendanceRuleRequest struct {
	OfficeLatitude  *float64 `json:"officeLatitude,omitempty"`
	OfficeLongitude *float64 `json:"officeLongitude,omitempty"`
	RadiusMeters    int      `json:"radiusMeters" binding:"required"`
	MaxLateMinutes  int      `json:"maxLateMinutes" binding:"required"`
	MaxLateCheckIn  int      `json:"maxLateCheckIn" binding:"required"`
	MaxLateCheckOut int      `json:"maxLateCheckOut" binding:"required"`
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
