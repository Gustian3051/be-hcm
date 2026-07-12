package models

import (
	"time"

	"github.com/google/uuid"
)

type Position struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	CompanyProfileID uuid.UUID       `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	CompanyProfile   *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`

	DepartmentID uuid.UUID   `gorm:"type:uuid;not null;index"`
	Department   *Department `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`

	Name string `gorm:"type:varchar(255);not null"`

	// Hierarchy & approval
	Level        int  `gorm:"not null;default:1;index" json:"level"` // 1=staff, 2=lead, 3=manager, 4=director
	IsManagerial bool `gorm:"not null;default:false" json:"isManagerial"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Employees []Employee `gorm:"foreignKey:PositionID" json:"employees,omitempty"`
}
