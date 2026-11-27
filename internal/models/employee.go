package models

import (
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"strings"
	"time"
)

type Employee struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	UserID           uuid.UUID  `gorm:"type:uuid;index" json:"userId,omitempty"`
	CompanyProfileID uuid.UUID  `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	DepartmentID     *uuid.UUID `gorm:"type:uuid" json:"departmentId,omitempty"`
	PositionID       *uuid.UUID `gorm:"type:uuid" json:"positionId,omitempty"`
	RoleID           uuid.UUID  `gorm:"type:uuid;index" json:"roleId,omitempty"`
	ShiftID          *uuid.UUID `gorm:"type:uuid;index" json:"shiftId,omitempty"`

	// personal information
	Picture         *string    `gorm:"size:255" json:"picture"`
	FullName        string     `gorm:"size:150" json:"fullName"`
	BirthPlace      *string    `gorm:"size:255" json:"birthPlace"`
	BirthDate       *time.Time `json:"birthDate"`
	Gender          *string    `gorm:"size:50" json:"gender"`
	KTPNumber       *string    `gorm:"size:50" json:"ktpNumber"`
	NPWPNumber      *string    `gorm:"size:50" json:"npwpNumber"`
	MaritalStatus   *string    `gorm:"size:50" json:"maritalStatus"`
	Citizenship     *string    `gorm:"size:50" json:"citizenship"`
	Religion        *string    `gorm:"size:50" json:"religion"`
	Address         *string    `gorm:"size:255" json:"address"`
	DomicileAddress *string    `gorm:"size:255" json:"domicileAddress"`
	BloodType       *string    `gorm:"size:50" json:"bloodType"`

	// work data
	IDCardNumber     *string         `gorm:"size:50" json:"idCardNumber"`
	JoinedDate       *time.Time      `json:"joinedDate"`
	EmploymentStatus string          `gorm:"size:50" json:"employmentStatus"`
	Role             *Role           `gorm:"foreignKey:RoleID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"role,omitempty"`
	Department       *Department     `gorm:"foreignKey:DepartmentID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"department,omitempty"`
	Position         *Position       `gorm:"foreignKey:PositionID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"position,omitempty"`
	Shift            *Shift          `gorm:"foreignKey:ShiftID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"shift,omitempty"`
	ResignDate       *time.Time      `json:"resignDate"`
	Status           string          `gorm:"size:50" json:"status"`
	CompanyProfile   *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`

	// information data
	PhoneNumber    *string `gorm:"size:50" json:"phoneNumber"`
	EmergencyPhone *string `gorm:"size:50" json:"emergencyPhone"`
	User           *User   `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"user,omitempty"`

	// education data
	LastEducation      *string         `gorm:"size:255" json:"lastEducation"`
	EducationInstitute *string         `gorm:"size:255" json:"educationInstitute"`
	Major              *string         `gorm:"size:255" json:"major"`
	GraduationYear     *string         `gorm:"size:50" json:"graduationYear"`
	Certification      *datatypes.JSON `gorm:"type:json" json:"certification"`

	// family data
	SpouseName *string         `gorm:"size:255" json:"spouseName"`
	Children   *datatypes.JSON `gorm:"type:json" json:"children"`

	// health data
	BPJSForHealth    *string    `gorm:"size:50" json:"bpjsForHealth"`
	BPJSForWork      *string    `gorm:"size:50" json:"bpjsForWork"`
	Height           *string    `gorm:"size:50" json:"height"`
	Weight           *string    `gorm:"size:50" json:"weight"`
	DiseaseHistory   *string    `gorm:"size:255" json:"diseaseHistory"`
	LastMedicalCheck *time.Time `json:"lastMedicalCheck"`

	// administrative data
	BankAccountNumber *string  `gorm:"size:50" json:"bankAccountNumber"`
	BankName          *string  `gorm:"size:255" json:"bankName"`
	BankAccountName   *string  `gorm:"size:255" json:"bankAccountName"`
	TaxStatus         *string  `gorm:"size:50" json:"taxStatus"`
	BasicSalary       *float64 `json:"basicSalary"`
	Allowances        *float64 `json:"allowances"`
	TotalIncome       *float64 `json:"totalIncome"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Attendances      []Attendance      `gorm:"foreignKey:EmployeeID" json:"attendances,omitempty"`
	ShiftAssignments []ShiftAssignment `gorm:"foreignKey:EmployeeID" json:"shiftAssignments,omitempty"`
	WorkPlans        []WorkPlan        `gorm:"foreignKey:CreatedByID" json:"workPlans,omitempty"`
	LeaveBalances    []LeaveBalance    `gorm:"foreignKey:EmployeeID" json:"leaveBalances,omitempty"`
	WorkLeaves       []WorkLeave       `gorm:"foreignKey:EmployeeID" json:"workLeaves,omitempty"`
}

// BeforeSave stores missing identity numbers as NULL, because empty strings would
// collide in the unique indexes.
func (e *Employee) BeforeSave(*gorm.DB) error {
	for _, number := range []**string{&e.KTPNumber, &e.NPWPNumber, &e.IDCardNumber} {
		if *number != nil && strings.TrimSpace(**number) == "" {
			*number = nil
		}
	}
	return nil
}
