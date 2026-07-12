package utils

import (
	"fmt"
	"humadify/internal/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func LogAction(tx *gorm.DB, userID, companyID uuid.UUID, action, ip string) error {
	var employee models.Employee
	employeeName := "New User"

	if err := tx.First(&employee, "user_id = ?", userID).Error; err == nil {
		employeeName = employee.FullName
	}

	var companyProfileID *uuid.UUID
	if companyID != uuid.Nil {
		companyProfileID = &companyID
	}

	logEntry := models.LogAction{
		ID:               uuid.New(),
		UserID:           &userID,
		CompanyProfileID: companyProfileID,
		Action:           fmt.Sprintf("%s by %s", action, employeeName),
		IPAddress:        ip,
		DateTime:         time.Now(),
	}

	if err := tx.Create(&logEntry).Error; err != nil {
		return fmt.Errorf("gagal membuat log: %w", err)
	}

	return nil
}

func LogApplicantAction(tx *gorm.DB, applicantID uuid.UUID, action, ipAddress string) error {
	var applicant models.Applicant
	if err := tx.Preload("JobVacancy").Preload("CompanyProfile").First(&applicant, "id = ?", applicantID).Error; err != nil {
		return fmt.Errorf("applicant not found: %w", err)
	}

	jobName := "unknown job"
	if applicant.JobVacancy != nil {
		jobName = applicant.JobVacancy.Position
	}

	companyName := "unknown company"
	if applicant.CompanyProfile != nil {
		companyName = applicant.CompanyProfile.Name
	}

	logEntry := models.LogAction{
		ID:               uuid.New(),
		UserID:           nil,
		CompanyProfileID: &applicant.CompanyProfileID,
		Action:           fmt.Sprintf("%s by applicant %s for job %s at company %s", action, applicant.FullName, jobName, companyName),
		IPAddress:        ipAddress,
		DateTime:         time.Now(),
	}

	if err := tx.Create(&logEntry).Error; err != nil {
		return fmt.Errorf("failed to create applicant log entry: %w", err)
	}

	return nil
}
