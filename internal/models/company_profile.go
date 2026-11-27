package models

import (
	"time"

	"github.com/google/uuid"
)

type CompanyProfile struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	IDCompany     *string `gorm:"type:varchar(255);uniqueIndex" json:"idCompany"`
	Name          string  `gorm:"type:varchar(255);not null" json:"name"`
	EmployeeCount int     `json:"employeeCount"`
	BussinessType string  `json:"bussinessType"`
	Picture       string  `json:"picture"`
	CoverPicture  string  `json:"coverPicture"`

	CurrentPackageID *uuid.UUID `gorm:"type:uuid" json:"currentPackageId"`
	CurrentPackage   *Package   `gorm:"foreignKey:CurrentPackageID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"currentPackage,omitempty"`

	EmailAddress       *string `gorm:"type:varchar(100)" json:"emailAddress"`
	PhoneNumberCompany *string `gorm:"type:varchar(50)" json:"phoneNumberCompany"`
	Website            *string `gorm:"type:varchar(255)" json:"website"`
	NPWP               *string `gorm:"type:varchar(20);uniqueIndex" json:"npwp"`
	FoundedYear        *string `gorm:"type:string" json:"foundedYear"`
	Instagram          *string `gorm:"type:varchar(100)" json:"instagram"`
	Facebook           *string `gorm:"type:varchar(100)" json:"facebook"`
	Youtube            *string `gorm:"type:varchar(100)" json:"youtube"`
	RegionCode         *string `gorm:"type:varchar(50);index" json:"regionCode"`
	Address            *string `gorm:"type:text" json:"address"`

	OwnerName        *string `gorm:"type:varchar(100)" json:"ownerName"`
	OwnerPosition    *string `gorm:"type:varchar(100)" json:"ownerPosition"`
	OwnerEmail       *string `gorm:"type:varchar(100)" json:"ownerEmail"`
	OwnerPhoneNumber *string `gorm:"type:varchar(50)" json:"phoneNumber"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Users                 []User                  `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"users,omitempty"`
	Employees             []Employee              `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"employees,omitempty"`
	Roles                 []Role                  `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"roles,omitempty"`
	Departments           []Department            `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"departments,omitempty"`
	Shifts                []Shift                 `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"shifts,omitempty"`
	Files                 []File                  `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"files,omitempty"`
	LogActions            []LogAction             `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"logActions,omitempty"`
	Attendances           []Attendance            `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"attendances,omitempty"`
	WorkLeaves            []WorkLeave             `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"workLeaves,omitempty"`
	CompanyPackageHistory []CompanyPackageHistory `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyPackageHistory,omitempty"`
	AttendanceRule        *AttendanceRule         `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"attendanceRule,omitempty"`
}
