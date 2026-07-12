package models

import (
	"github.com/google/uuid"
	"time"
)

type Applicant struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	CompanyProfileID uuid.UUID `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	JobVacancyID     uuid.UUID `gorm:"type:uuid;not null;index" json:"jobVacancyId"`

	CompanyProfile *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`
	JobVacancy     *JobVacancy     `gorm:"foreignKey:JobVacancyID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"jobVacancy,omitempty"`

	FullName        string    `gorm:"size:150;not null" json:"fullName"`
	PhoneNumber     string    `gorm:"size:50;not null" json:"phoneNumber"`
	Email           string    `gorm:"size:100" json:"email"`
	Address         string    `gorm:"size:255" json:"address"`
	BirthPlace      string    `gorm:"size:255" json:"birthPlace"`
	BirthDate       time.Time `json:"birthDate"`
	Gender          string    `gorm:"size:50" json:"gender"`
	CVFile          string    `gorm:"size:255" json:"cvFile"`
	CertificateFile string    `gorm:"size:255" json:"certificateFile"`
	Resume          string    `gorm:"size:255" json:"resume"`
	Status          string    `gorm:"size:50;default:'pending'" json:"status"`

	AppliedAt time.Time `json:"appliedAt"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
