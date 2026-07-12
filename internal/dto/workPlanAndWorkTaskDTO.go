package dto

type WorkPlanRequest struct {
	Name        string   `json:"name" validate:"required"`
	Description string   `json:"description" validate:"required"`
	StartDate   string   `json:"startDate" validate:"required"`
	EndDate     string   `json:"endDate" validate:"required"`
	Status      string   `json:"status" validate:"required"`
	Department  []string `json:"department,omitempty"`
}

//
// ────────────────────────────────────────────────
//   WORK TASK REQUEST DTO
// ────────────────────────────────────────────────
//

type WorkTaskRequest struct {
	Name       string   `json:"name,omitempty"`
	StartDate  string   `json:"startDate,omitempty"`
	EndDate    string   `json:"endDate,omitempty"`
	Status     string   `json:"status,omitempty"`
	Priority   string   `json:"priority,omitempty"`
	AssignedTo []string `json:"assignedTo,omitempty"`
}

//
// ────────────────────────────────────────────────
//   WORK PLAN AND WORK TASK PAYLOAD DTO
// ────────────────────────────────────────────────
//

type DepartmentList struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type AssignedEmployees struct {
	ID       string `json:"id"`
	FullName string `json:"fullName"`
}

type WorkPlanPayload struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	StartDate   string           `json:"startDate"`
	EndDate     string           `json:"endDate"`
	Status      string           `json:"status"`
	Department  []DepartmentList `json:"department,omitempty"`
	CreatedBy   string           `json:"createdBy"`
}

type WorkTaskPayload struct {
	ID          string              `json:"id"`
	WorkPlanID  string              `json:"workPlanId"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Status      string              `json:"status"`
	Priority    string              `json:"priority"`
	StartDate   string              `json:"startDate"`
	EndDate     string              `json:"endDate"`
	AssignedTo  []AssignedEmployees `json:"assignedTo,omitempty"`
	CreatedBy   string              `json:"createdBy"`
	CreatedAt   string              `json:"createdAt"`
	UpdatedAt   string              `json:"updatedAt"`
}

type DataWorkPlan struct {
	Count int               `json:"count"`
	Data  []WorkPlanPayload `json:"data"`
}

//
// ────────────────────────────────────────────────
//   WORK TASK RESPONSE DTO
// ────────────────────────────────────────────────
//

type DataWorkTask struct {
	Count int               `json:"count"`
	Data  []WorkTaskPayload `json:"data"`
}
