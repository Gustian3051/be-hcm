package dto

import (
	"mime/multipart"
)

type ApplicantRequest struct {
	FullName        string                `form:"fullName" json:"fullName" binding:"required"`
	PhoneNumber     string                `form:"phoneNumber" json:"phoneNumber" binding:"required"`
	Email           string                `form:"email" json:"email" binding:"required,email"`
	Address         string                `form:"address" json:"address" binding:"required"`
	BirthPlace      string                `form:"birthPlace" json:"birthPlace" binding:"required"`
	BirthDate       string                `form:"birthDate" json:"birthDate" binding:"required"`
	Gender          string                `form:"gender" json:"gender" binding:"required"`
	CVFile          *multipart.FileHeader `form:"cvFile" json:"cvFile" binding:"required"`
	CertificateFile *multipart.FileHeader `form:"certificateFile" json:"certificateFile" binding:"required"`
	Resume          string                `form:"resume" json:"resume"`
}

type ApplicantPayload struct {
	ID               string `json:"id"`
	JobVacancyID     string `json:"jobVacancyId"`
	CompanyProfileID string `json:"companyProfileId"`
	PositionApplied  string `json:"positionApplied"`
	FullName         string `json:"fullName"`
	PhoneNumber      string `json:"phoneNumber"`
	Email            string `json:"email"`
	Address          string `json:"address"`
	BirthPlace       string `json:"birthPlace"`
	BirthDate        string `json:"birthDate"`
	Gender           string `json:"gender"`
	CVFileURL        string `json:"cvFileUrl,omitempty"`
	CertificateURL   string `json:"certificateUrl,omitempty"`
	Resume           string `json:"resume,omitempty"`
	Status           string `json:"status"`
	AppliedAt        string `json:"appliedAt"`
}

type ApprovalApplicantRequest struct {
	// RoleID is required when status is "approved".
	RoleID       string `json:"roleId,omitempty"`
	DepartmentID string `json:"departmentId,omitempty"`
	PositionID   string `json:"positionId,omitempty"`
	Status       string `json:"status" binding:"required"`
}

type DataApplicant struct {
	Count int                `json:"count"`
	Data  []ApplicantPayload `json:"data"`
}
