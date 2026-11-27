package dto

import (
	"mime/multipart"
	"time"
)

type EmployeeRequest struct {
	IDCardNumber     *string   `json:"idCardNumber" binding:"omitempty"`
	Email            string    `json:"email" binding:"required,email"`
	FullName         string    `json:"fullName" binding:"required"`
	DepartmentID     string    `json:"departmentId" binding:"required"`
	PositionID       string    `json:"positionId" binding:"required"`
	RoleID           string    `json:"roleId" binding:"required"`
	EmploymentStatus string    `json:"employmentStatus" binding:"omitempty"`
	JoinedDate       time.Time `json:"joinedDate"`
	Status           string    `json:"status,omitempty"`
	IsVerified       *bool     `json:"isVerified,omitempty"`
}

type ImportEmployeesRequest struct {
	File *multipart.FileHeader `form:"file" binding:"required"`
}

type EmployeePayload struct {
	ID               string `json:"id"`
	DepartmentID     string `json:"departmentId,omitempty"`
	PositionID       string `json:"positionId,omitempty"`
	RoleID           string `json:"roleId,omitempty"`
	IDCardNumber     string `json:"idCardNumber"`
	Email            string `json:"email"`
	FullName         string `json:"fullName"`
	DepartmentName   string `json:"departmentName,omitempty"`
	PositionName     string `json:"positionName,omitempty"`
	RoleName         string `json:"roleName,omitempty"`
	EmploymentStatus string `json:"employmentStatus"`
	JoinedDate       string `json:"joinedDate"`
	Status           string `json:"status"`
	IsVerified       bool   `json:"isVerified"`
}

type Certification struct {
	Name string `json:"name"`
}

type Children struct {
	Name string `json:"name"`
}

type DataEmployee struct {
	Count int               `json:"count"`
	Data  []EmployeePayload `json:"data"`
}

type EmployeeDetailResponse struct {
	ID string `json:"id"`

	// === INFORMASI PRIBADI ===
	Picture         string `json:"picture"`
	FullName        string `json:"fullName"`
	BirthPlace      string `json:"birthPlace"`
	BirthDate       string `json:"birthDate"`
	Gender          string `json:"gender"`
	KTPNumber       string `json:"ktpNumber"`
	NPWPNumber      string `json:"npwpNumber"`
	MaritalStatus   string `json:"maritalStatus"`
	Citizenship     string `json:"citizenship"`
	Religion        string `json:"religion"`
	Address         string `json:"address"`
	DomicileAddress string `json:"domicileAddress"`
	BloodType       string `json:"bloodType"`
	Email           string `json:"email"`

	// === DATA PEKERJAAN ===
	IsVerified       bool                  `json:"isVerified"`
	IDCardNumber     string                `json:"idCardNumber"`
	JoinedDate       string                `json:"joinedDate"`
	EmploymentStatus string                `json:"employmentStatus"`
	ResignDate       string                `json:"resignDate"`
	Status           string                `json:"status"`
	Role             RolePermissionPayload `json:"role,omitempty"`
	Department       DepartmentPayload     `json:"department,omitempty"`
	Position         PositionInfo          `json:"position,omitempty"`
	Shift            ShiftInfo             `json:"shift,omitempty"`

	// === INFORMASI KONTAK ===
	PhoneNumber    string `json:"phoneNumber"`
	EmergencyPhone string `json:"emergencyPhone"`

	// === DATA PENDIDIKAN DAN SERTIFIKASI ===
	LastEducation      string          `json:"lastEducation"`
	EducationInstitute string          `json:"educationInstitute"`
	Major              string          `json:"major"`
	GraduationYear     string          `json:"graduationYear"`
	Certification      []Certification `json:"certification"`

	// === DATA KELUARGA ===
	SpouseName string     `json:"spouseName"`
	Children   []Children `json:"children"`

	// === DATA KESEHATAN ===
	BPJSForHealth    string `json:"bpjsForHealth"`
	BPJSForWork      string `json:"bpjsForWork"`
	Height           string `json:"height"`
	Weight           string `json:"weight"`
	DiseaseHistory   string `json:"diseaseHistory"`
	LastMedicalCheck string `json:"lastMedicalCheck"`

	// === DATA ADMINISTRASI DAN PAYROLL ===
	BankAccountNumber string `json:"bankAccountNumber"`
	BankName          string `json:"bankName"`
	BankAccountName   string `json:"bankAccountName"`
	TaxStatus         string `json:"taxStatus"`
	BasicSalary       string `json:"basicSalary"`
	Allowances        string `json:"allowances"`
	TotalIncome       string `json:"totalIncome"`
}

// ImportResult reports the stored employees and why other rows were skipped.
type ImportResult struct {
	Count  int               `json:"count"`
	Data   []EmployeePayload `json:"data"`
	Errors []string          `json:"errors"`
}
