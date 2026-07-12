package dto

type RolePermissionRequest struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	PermissionsIDs []string `json:"permissionsIDs"`
}

type RolePermissionPayload struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Permissions []PermissionInfo `json:"permissions"`
}

type PermissionInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Action   string `json:"action"`
	Resource string `json:"resource"`
}

type DataRoleAndPermission struct {
	Count int                     `json:"count"`
	Data  []RolePermissionPayload `json:"data"`
}
