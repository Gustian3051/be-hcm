package dto

//
// ────────────────────────────────────────────────
//   DEPARTMENT REQUEST DTO
// ────────────────────────────────────────────────
//

type DepartmentRequest struct {
	Name string `json:"name"`
}

//
// ────────────────────────────────────────────────
//   DEPARTMENT RESPONSE DTO
// ────────────────────────────────────────────────
//

type DepartmentPayload struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"createdAt"`
}

type DataDepartment struct {
	Count int                 `json:"count"`
	Data  []DepartmentPayload `json:"data"`
}
