package dto

type AssignShiftRequest struct {
	EmployeeIDs []string `json:"employeeIDs" binding:"required,min=1"`
	ShiftID     string   `json:"shiftId" binding:"required"`
}

type SwitchShiftRequest struct {
	FromShiftID string   `json:"fromShiftID" binding:"required"`
	ToShiftID   string   `json:"toShiftID" binding:"required"`
	EmployeeIDs []string `json:"employeeIDs" binding:"required,min=1"`
}

type RemoveShiftRequest struct {
	EmployeeIDs []string `json:"employeeIDs" binding:"required,min=1"`
	ShiftID     string   `json:"shiftId" binding:"required"`
}

type AssignShiftInfo struct {
	ID              string `json:"id"`
	EmployeeID      string `json:"employeeId"`
	ShiftID         string `json:"shiftId"`
	IDCardNumber    string `json:"idCardNumber"`
	EmployeeName    string `json:"employeeName"`
	EmployeePicture string `json:"employeePicture"`

	ShiftName string `json:"shiftName"`

	IsActive bool `json:"isActive"`
}

type AssignShiftData struct {
	Count int               `json:"count"`
	Data  []AssignShiftInfo `json:"data"`
}
