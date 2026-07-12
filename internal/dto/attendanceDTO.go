package dto

type AttendanceRequest struct {
	EmployeeID string   `json:"employeeId" binding:"required"`
	ShiftID    string   `json:"shiftId" binding:"required"`
	Latitude   *float64 `json:"latitude,omitempty"`
	Longitude  *float64 `json:"longitude,omitempty"`
}

type AttendanceInfo struct {
	ID         string `json:"id"`
	EmployeeID string `json:"employeeId"`
	ShiftID    string `json:"shiftId"`

	ShiftName    string `json:"shiftName"`
	StartTime    string `json:"startTime"`
	EndTime      string `json:"endTime"`
	IDCardNumber string `json:"idCardNumber"`
	EmployeeName string `json:"employeeName"`
	Date         string `json:"date"`

	// Check-in
	CheckInTime   *string `json:"checkInTime,omitempty"`
	StatusCheckIn string  `json:"statusCheckIn,omitempty"`
	CheckInNote   *string `json:"checkInNote,omitempty"`

	// Check-out
	CheckOutTime   *string `json:"checkOutTime,omitempty"`
	StatusCheckOut string  `json:"statusCheckOut,omitempty"`
	CheckOutNote   *string `json:"checkOutNote,omitempty"`
	WorkDuration   *string `json:"workDuration,omitempty"`

	// Lokasi
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
}

type DataAttendance struct {
	Count int              `json:"count"`
	Data  []AttendanceInfo `json:"data"`
}

type AttendanceDownloadRequest struct {
	Month  *int   `form:"month" json:"month"`
	Format string `form:"format" json:"format" binding:"required,oneof=pdf csv"`
}

type GetEmployeeShiftResponse struct {
	ShiftAssignmentID string    `json:"shiftAssignmentId"`
	EmployeeID        string    `json:"employeeId"`
	Shift             ShiftInfo `json:"shift"`
}
