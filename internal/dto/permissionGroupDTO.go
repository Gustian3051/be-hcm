package dto

import "humadify/internal/models"

type PermissionGroup struct {
	GroupName   string              `json:"groupName"`
	Permissions []models.Permission `json:"permissions"`
}

type ResponsePermissionGroup struct {
	Message string            `json:"message"`
	Data    []PermissionGroup `json:"data"`
}
