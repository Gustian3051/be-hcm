package models

type WorkPlanDepartment struct {
	WorkPlanID   string `gorm:"type:uuid;not null;index" json:"workPlanId"`
	DepartmentID string `gorm:"type:uuid;not null;index" json:"departmentId"`
}

type WorkTaskAssignees struct {
	WorkTaskID string `gorm:"type:uuid;not null;index" json:"workTaskId"`
	EmployeeID string `gorm:"type:uuid;not null;index" json:"employeeId"`
}
