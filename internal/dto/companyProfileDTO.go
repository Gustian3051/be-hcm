package dto

import "mime/multipart"

type GeneralInformationUpdate struct {
	Name          string                `form:"name" json:"name" binding:"required"`
	BussinessType string                `form:"bussinessType" json:"bussinessType" binding:"required"`
	CoverPicture  *multipart.FileHeader `form:"coverPicture" json:"coverPicture" binding:"omitempty"`
	Picture       *multipart.FileHeader `form:"picture" json:"picture" binding:"omitempty"`
}

type CompanyInformationUpdate struct {
	CompanyEmail     string `form:"companyEmail" json:"companyEmail" binding:"required,email"`
	CompanyTelephone string `form:"companyTelephone" json:"companyTelephone" binding:"required"`
	Website          string `form:"website" json:"website" binding:"required"`
	NPWP             string `form:"npwp" json:"npwp" binding:"required"`
	RegionCode       string `form:"regionCode" json:"regionCode" binding:"required"`
	Address          string `form:"address" json:"address" binding:"required"`
	Instagram        string `form:"instagram" json:"instagram" binding:"required"`
	Facebook         string `form:"facebook" json:"facebook" binding:"required"`
	Youtube          string `form:"youtube" json:"youtube" binding:"required"`
}

type OwnerInformationUpdate struct {
	OwnerName        *string `form:"ownerName" json:"ownerName" binding:"omitempty"`
	OwnerPosition    *string `form:"ownerPosition" json:"ownerPosition" binding:"omitempty"`
	OwnerEmail       *string `form:"ownerEmail" json:"ownerEmail" binding:"omitempty,email"`
	OwnerPhoneNumber *string `form:"ownerPhoneNumber" json:"ownerPhoneNumber" binding:"omitempty"`
}

type FileDocument struct {
	FileName string                `form:"fileName" json:"fileName" binding:"required"`
	File     *multipart.FileHeader `form:"file" json:"file" binding:"required"`
}

type FileDocumentData struct {
	ID       string `json:"id"`
	FileName string `json:"fileName"`
	File     string `json:"file"`
}

type CompanyProfileResponse struct {
	ID string `json:"id"`
	// General Information
	IDCompany     string `json:"idCompany"`
	CoverPicture  string `json:"coverPicture"`
	Picture       string `json:"picture"`
	Name          string `json:"name"`
	BussinessType string `json:"bussinessType"`
	EmployeeCount int    `json:"employeeCount"`
	PackageName   string `json:"packageName"`
	JoinedDate    string `json:"joinedDate"`
	IsActive      bool   `json:"isActive"`

	// Company Information
	Email      string `json:"email"`
	Telephone  string `json:"telephone"`
	Website    string `json:"website"`
	NPWP       string `json:"npwp"`
	RegionCode string `json:"regionCode"`
	Address    string `json:"address"`
	Instagram  string `json:"instagram"`
	Facebook   string `json:"facebook"`
	Youtube    string `json:"youtube"`

	// Owner Information
	OwnerName        string `json:"ownerName"`
	OwnerPosition    string `json:"ownerPosition"`
	OwnerEmail       string `json:"ownerEmail"`
	OwnerPhoneNumber string `json:"ownerPhoneNumber"`

	// File Document
	File []FileDocumentData `json:"file"`
}
