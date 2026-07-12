package models

import (
	"time"

	"github.com/google/uuid"
)

type LogAction struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	UserID           *uuid.UUID `gorm:"type:uuid;index" json:"userId,omitempty"`
	CompanyProfileID *uuid.UUID `gorm:"type:uuid;index" json:"companyProfileId"`

	User           *User           `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"user,omitempty"`
	CompanyProfile *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"companyProfile,omitempty"`

	Action    string    `gorm:"type:varchar(255);not null" json:"action"`
	IPAddress string    `gorm:"type:varchar(50)" json:"ipAddress"`
	DateTime  time.Time `gorm:"autoCreateTime" json:"dateTime"`
}
