package dto

type PositionRequest struct {
	DepartmentID string `json:"departmentId"`
	Name         string `json:"name"`
	Level        int    `json:"level"`
	IsManagerial bool   `json:"isManagerial"`
}

type PositionInfo struct {
	ID           string            `json:"id"`
	Department   DepartmentPayload `json:"department"`
	Name         string            `json:"name"`
	Level        int               `json:"level"`
	IsManagerial bool              `json:"isManagerial"`
}

type DataPosition struct {
	Count int            `json:"count"`
	Data  []PositionInfo `json:"data"`
}
