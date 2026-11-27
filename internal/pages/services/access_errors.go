package services

import "errors"

var (
	ErrPrivilegeEscalation   = errors.New("action requires permissions you do not have")
	ErrProtectedRole         = errors.New("the Admin role is protected")
	ErrRoleInUse             = errors.New("role is still assigned to employees")
	ErrInvalidLoginChallenge = errors.New("invalid or expired login session")
)
