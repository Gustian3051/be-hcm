package services

import (
	"context"
	"fmt"
	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ApplicantManagementServiceInterface interface {
	UpdateApplicantStatus(ctx context.Context, applicantID, companyProfileID, userID uuid.UUID, req *dto.ApprovalApplicantRequest, ipAddress string) (*dto.ApplicantPayload, error)
	DataApplicant(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataApplicant, error)
	DetailApplicant(ctx context.Context, companyProfileID, applicantID uuid.UUID) (*dto.ApplicantPayload, error)
}

type ApplicantManagementService struct {
	DB *gorm.DB
}

func NewApplicantManagementService(db *gorm.DB) ApplicantManagementServiceInterface {
	return &ApplicantManagementService{DB: db}
}

func mapApplicantToResponseWithPresigned(ctx context.Context, a models.Applicant, db *gorm.DB) (dto.ApplicantPayload, error) {
	var birthDateStr, appliedAtStr string
	if !a.BirthDate.IsZero() {
		birthDateStr = helpers.DateFormat(a.BirthDate)
	}
	if !a.AppliedAt.IsZero() {
		appliedAtStr = a.AppliedAt.Format("2006-01-02 15:04:05")
	}

	var cvURL, certURL string
	if a.CVFile != "" {
		u, err := utils.GeneratePresignedURL(ctx, a.CVFile, time.Minute*10)
		if err != nil {
			return dto.ApplicantPayload{}, fmt.Errorf("failed to generate CV URL: %w", err)
		}
		cvURL = u
	}
	if a.CertificateFile != "" {
		u, err := utils.GeneratePresignedURL(ctx, a.CertificateFile, time.Minute*10)
		if err != nil {
			return dto.ApplicantPayload{}, fmt.Errorf("failed to generate certificate URL: %w", err)
		}
		certURL = u
	}

	var jobVacancy models.JobVacancy
	position := "-"
	if err := db.First(&jobVacancy, "id = ?", a.JobVacancyID).Error; err == nil {
		position = jobVacancy.Position
	}

	return dto.ApplicantPayload{
		ID:               a.ID.String(),
		FullName:         a.FullName,
		PhoneNumber:      a.PhoneNumber,
		Email:            a.Email,
		Address:          a.Address,
		BirthPlace:       a.BirthPlace,
		BirthDate:        birthDateStr,
		Gender:           a.Gender,
		CVFileURL:        cvURL,
		CertificateURL:   certURL,
		Resume:           a.Resume,
		Status:           a.Status,
		AppliedAt:        appliedAtStr,
		JobVacancyID:     a.JobVacancyID.String(),
		CompanyProfileID: a.CompanyProfileID.String(),
		PositionApplied:  position,
	}, nil
}

func (s *ApplicantManagementService) UpdateApplicantStatus(ctx context.Context, applicantID, companyProfileID, userID uuid.UUID, req *dto.ApprovalApplicantRequest, ipAddress string) (*dto.ApplicantPayload, error) {

	var result *dto.ApplicantPayload

	status := strings.ToLower(req.Status)
	validStatus := map[string]bool{
		"pending":   true,
		"candidate": true,
		"rejected":  true,
		"approved":  true,
	}
	if !validStatus[status] {
		return nil, fmt.Errorf("invalid status: %s", req.Status)
	}
	req.Status = status

	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		var applicant models.Applicant
		if err := tx.
			Preload("CompanyProfile").
			Preload("JobVacancy").
			First(&applicant, "id = ? AND company_profile_id = ?", applicantID, companyProfileID).
			Error; err != nil {
			return fmt.Errorf("applicant not found: %w", err)
		}

		var approver models.Employee
		if err := tx.Preload("Position").Where("user_id = ?", userID).First(&approver).Error; err != nil {
			return fmt.Errorf("approver not found: %w", err)
		}

		if !approver.Position.IsManagerial {
			return fmt.Errorf("approver does not have managerial rights")
		}

		oldStatus := applicant.Status
		applicant.Status = req.Status

		if err := tx.Save(&applicant).Error; err != nil {
			return fmt.Errorf("failed to update status: %w", err)
		}

		if req.Status == "approved" {

			var existingEmployee models.Employee
			if err := tx.Where("email = ?", applicant.Email).First(&existingEmployee).Error; err == nil {
				return fmt.Errorf("employee already exists for this applicant")
			}

			companyName := "Perusahaan"
			if applicant.CompanyProfile != nil && applicant.CompanyProfile.Name != "" {
				companyName = applicant.CompanyProfile.Name
			}

			jobPosition := "posisi"
			if applicant.JobVacancy != nil && applicant.JobVacancy.Position != "" {
				jobPosition = applicant.JobVacancy.Position
			}

			password, err := utils.GeneratePassword(10)
			if err != nil {
				return fmt.Errorf("failed generate password: %w", err)
			}
			passwordHash, err := utils.HashPassword(password)
			if err != nil {
				return fmt.Errorf("failed hash generated password: %w", err)
			}
			newUser := models.User{
				ID:               uuid.New(),
				CompanyProfileID: &companyProfileID,
				Email:            strings.ToLower(strings.TrimSpace(applicant.Email)),
				Password:         passwordHash,
				IsVerified:       false,
				NeedsProfile:     false,
				CreatedAt:        time.Now(),
				UpdatedAt:        time.Now(),
			}

			if err := tx.Create(&newUser).Error; err != nil {
				return fmt.Errorf("failed to create new user: %w", err)
			}

			now := time.Now()
			newEmployee := models.Employee{
				ID:               uuid.New(),
				UserID:           newUser.ID,
				CompanyProfileID: applicant.CompanyProfileID,
				FullName:         applicant.FullName,
				PhoneNumber:      &applicant.PhoneNumber,
				Address:          &applicant.Address,
				Status:           "active",
				JoinedDate:       &now,
				CreatedAt:        now,
				UpdatedAt:        now,
				PositionID:       &approver.Position.ID,
			}

			if err := tx.Create(&newEmployee).Error; err != nil {
				return fmt.Errorf("failed to create employee record: %w", err)
			}

			// Kirim email ke applicant
			subject := "Selamat! Anda Diterima"
			message := fmt.Sprintf(
				"Halo %s,\n\n"+
					"Selamat! Anda telah diterima untuk %s di %s.\n"+
					"Tim kami akan segera menghubungi Anda.\n\n"+
					"Akun Anda telah dibuat:\n"+
					"Email: %s\nPassword: %s\n\n"+
					"Silakan login dan segera ubah password Anda.\n\n"+
					"Salam,\nTim HRD %s",
				applicant.FullName,
				jobPosition,
				companyName,
				newUser.Email,
				password,
				companyName,
			)

			if err := utils.SendEmail(applicant.Email, subject, message); err != nil {
				return fmt.Errorf("failed to send approval email: %w", err)
			}
		}

		if err := utils.LogAction(
			tx,
			userID,
			companyProfileID,
			fmt.Sprintf("Update applicant status from %s to %s by approver level %d", oldStatus, req.Status, approver.Position.Level),
			ipAddress,
		); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp, err := mapApplicantToResponseWithPresigned(ctx, applicant, tx)
		if err != nil {
			return fmt.Errorf("failed to map applicant: %w", err)
		}
		result = &resp

		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *ApplicantManagementService) DataApplicant(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataApplicant, error) {
	var applicants []models.Applicant
	var payloads []dto.ApplicantPayload

	if err := s.DB.WithContext(ctx).
		Where("company_profile_id = ?", companyProfileID).
		Order("applied_at DESC").
		Find(&applicants).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch applicants: %w", err)
	}

	for _, a := range applicants {
		payload, err := mapApplicantToResponseWithPresigned(ctx, a, s.DB)
		if err != nil {
			return nil, fmt.Errorf("failed to map applicant %s: %w", a.ID, err)
		}
		payloads = append(payloads, payload)
	}

	resp := &dto.DataApplicant{
		Count: len(payloads),
		Data:  payloads,
	}

	return resp, nil
}

func (s *ApplicantManagementService) DetailApplicant(ctx context.Context, companyProfileID, applicantID uuid.UUID) (*dto.ApplicantPayload, error) {
	var applicant models.Applicant

	err := s.DB.WithContext(ctx).
		Where("id = ? AND company_profile_id = ?", applicantID, companyProfileID).
		First(&applicant).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("applicant not found")
		}
		return nil, fmt.Errorf("failed to fetch applicant: %w", err)
	}

	resp, err := mapApplicantToResponseWithPresigned(ctx, applicant, s.DB)
	if err != nil {
		return nil, err
	}
	return &resp, nil

}
