package models

import (
	"time"

	"github.com/google/uuid"
)

type WorkPlan struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	CompanyProfileID uuid.UUID      `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	CompanyProfile   CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	CreatedByID uuid.UUID `gorm:"type:uuid;not null;index" json:"createdById"`
	CreatedBy   Employee  `gorm:"foreignKey:CreatedByID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	Name        string     `gorm:"type:varchar(150);not null" json:"name"`
	Description string     `gorm:"type:text" json:"description"`
	StartDate   *time.Time `json:"startDate"`
	EndDate     *time.Time `json:"endDate"`

	Status string `gorm:"type:varchar(20);not null;default:'to do'" json:"status"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Departments []Department `gorm:"many2many:work_plan_departments;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"departments"`
	Tasks       []WorkTask   `gorm:"foreignKey:WorkPlanID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"tasks"`
}

type WorkTask struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	CompanyProfileID uuid.UUID      `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	CompanyProfile   CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	WorkPlanID uuid.UUID `gorm:"type:uuid;not null;index" json:"workPlanId"`
	WorkPlan   WorkPlan  `gorm:"foreignKey:WorkPlanID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	CreatedByID uuid.UUID `gorm:"type:uuid;not null;index" json:"createdById"`
	CreatedBy   Employee  `gorm:"foreignKey:CreatedByID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	Name      string     `gorm:"type:varchar(150);not null" json:"name"`
	Status    string     `gorm:"type:varchar(20);not null;default:'to do'" json:"status"`
	Priority  string     `gorm:"type:varchar(10);not null;" json:"priority"` // low, medium, high
	StartDate *time.Time `json:"startDate"`
	EndDate   *time.Time `json:"endDate"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	AssignedEmployees []Employee `gorm:"many2many:work_task_assignees;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"assignedEmployees"`
}
