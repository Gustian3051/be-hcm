package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type JobVacancy struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	CompanyProfileID uuid.UUID  `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	CreatedByID      uuid.UUID  `gorm:"type:uuid;index" json:"createdById,omitempty"`
	UpdatedByID      *uuid.UUID `gorm:"type:uuid;index" json:"updatedById,omitempty"`

	CompanyProfile *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`
	CreatedBy      *Employee       `gorm:"foreignKey:CreatedByID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"createdBy,omitempty"`
	UpdatedBy      *Employee       `gorm:"foreignKey:UpdatedByID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"updatedBy,omitempty"`

	Location       string         `gorm:"type:varchar(255);not null" json:"location"`
	Position       string         `gorm:"type:varchar(255);not null" json:"position"`
	JobType        string         `gorm:"type:varchar(100);not null" json:"jobType"` // e.g. full-time, part-time
	Description    string         `gorm:"type:text;not null" json:"description"`
	Qualifications datatypes.JSON `gorm:"type:jsonb;not null" json:"qualifications"`

	PublishedDate time.Time `gorm:"not null" json:"publishedDate"`
	ClosedDate    time.Time `gorm:"not null" json:"closedDate"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Applicants []Applicant `gorm:"foreignKey:JobVacancyID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"applicants,omitempty"`
}
