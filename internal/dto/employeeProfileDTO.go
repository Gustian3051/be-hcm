package dto

import (
	"mime/multipart"
	"time"
)

type UpdateProfilePictureRequest struct {
	Picture *multipart.FileHeader `form:"picture" json:"picture"` // file upload
}

type UpdateEmployeeProfileRequest struct {
	// === INFORMASI PRIBADI ===
	Picture         *multipart.FileHeader `form:"picture" json:"picture"` // file upload
	FullName        *string               `form:"fullName" json:"fullName"`
	BirthPlace      *string               `form:"birthPlace" json:"birthPlace"`
	BirthDate       *time.Time            `form:"birthDate" json:"birthDate"` // format: yyyy-mm-dd
	Gender          *string               `form:"gender" json:"gender"`
	KTPNumber       *string               `form:"ktpNumber" json:"ktpNumber"`
	NPWPNumber      *string               `form:"npwpNumber" json:"npwpNumber"`
	MaritalStatus   *string               `form:"maritalStatus" json:"maritalStatus"`
	Citizenship     *string               `form:"citizenship" json:"citizenship"`
	Religion        *string               `form:"religion" json:"religion"`
	Address         *string               `form:"address" json:"address"`
	DomicileAddress *string               `form:"domicileAddress" json:"domicileAddress"`
	BloodType       *string               `form:"bloodType" json:"bloodType"`

	// === INFORMASI KONTAK ===
	PhoneNumber    *string `form:"phoneNumber" json:"phoneNumber"`
	EmergencyPhone *string `form:"emergencyPhone" json:"emergencyPhone"`

	// === DATA PENDIDIKAN DAN SERTIFIKASI ===
	LastEducation      *string `form:"lastEducation" json:"lastEducation"`
	EducationInstitute *string `form:"educationInstitute" json:"educationInstitute"`
	Major              *string `form:"major" json:"major"`
	GraduationYear     *string `form:"graduationYear" json:"graduationYear"`
	CertificationJSON  *string `form:"certificationJSON" json:"certificationJSON"` // kirim JSON string dari frontend

	// === DATA KELUARGA ===
	SpouseName   *string `form:"spouseName" json:"spouseName"`
	ChildrenJSON *string `form:"childrenJSON" json:"childrenJSON"` // kirim JSON string dari frontend

	// === DATA KESEHATAN ===
	BPJSForHealth    *string    `form:"bpjsForHealth" json:"bpjsForHealth"`
	BPJSForWork      *string    `form:"bpjsForWork" json:"bpjsForWork"`
	Height           *string    `form:"height" json:"height"`
	Weight           *string    `form:"weight" json:"weight"`
	DiseaseHistory   *string    `form:"diseaseHistory" json:"diseaseHistory"`
	LastMedicalCheck *time.Time `form:"lastMedicalCheck" json:"lastMedicalCheck"`

	// === DATA ADMINISTRASI DAN PAYROLL ===
	BankAccountNumber *string  `form:"bankAccountNumber" json:"bankAccountNumber"`
	BankName          *string  `form:"bankName" json:"bankName"`
	BankAccountName   *string  `form:"bankAccountName" json:"bankAccountName"`
	TaxStatus         *string  `form:"taxStatus" json:"taxStatus"`
	BasicSalary       *float64 `form:"basicSalary" json:"basicSalary"`
	Allowances        *float64 `form:"allowances" json:"allowances"`
	TotalIncome       *float64 `form:"totalIncome" json:"totalIncome"`
}
