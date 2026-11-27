package services

import (
	"context"
	"fmt"
	"github.com/casbin/casbin/v2"
	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ApplicantManagementServiceInterface interface {
	UpdateApplicantStatus(ctx context.Context, applicantID, companyProfileID, userID uuid.UUID, req *dto.ApprovalApplicantRequest, ipAddress string) (*dto.ApplicantPayload, error)
	DataApplicant(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataApplicant, error)
	DetailApplicant(ctx context.Context, companyProfileID, applicantID uuid.UUID) (*dto.ApplicantPayload, error)
}

type ApplicantManagementService struct {
	Enforcer *casbin.SyncedEnforcer
	DB       *gorm.DB
}

func NewApplicantManagementService(db *gorm.DB, enforcer *casbin.SyncedEnforcer) ApplicantManagementServiceInterface {
	return &ApplicantManagementService{DB: db, Enforcer: enforcer}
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

	var (
		result  *dto.ApplicantPayload
		welcome *newAccountMail
	)
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var applicant models.Applicant
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&applicant, "id = ? AND company_profile_id = ?", applicantID, companyProfileID).
			Error; err != nil {
			return fmt.Errorf("applicant not found: %w", err)
		}
		if strings.EqualFold(applicant.Status, "approved") {
			return ErrApplicantProcessed
		}

		approver, err := loadApprover(tx, userID, companyProfileID)
		if err != nil {
			return err
		}
		if !isAdminEmployee(approver) && (approver.Position == nil || !approver.Position.IsManagerial) {
			return ErrInsufficientAuthority
		}

		oldStatus := applicant.Status
		applicant.Status = req.Status
		if err := tx.Model(&applicant).Update("status", req.Status).Error; err != nil {
			return fmt.Errorf("failed to update status: %w", err)
		}

		if req.Status == "approved" {
			welcome, err = hireApplicant(tx, userID, applicant, req)
			if err != nil {
				return err
			}
		}

		if err := utils.LogAction(tx, userID, companyProfileID,
			fmt.Sprintf("Update applicant status from %s to %s", oldStatus, req.Status), ipAddress); err != nil {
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

	if welcome != nil {
		syncPolicies(s.DB, s.Enforcer, companyProfileID)
		// Sent after commit: a mail failure must not undo the hire, and the
		// account can still be recovered through forgot password.
		go func(mail newAccountMail) {
			if err := utils.SendEmail(mail.to, "Selamat! Anda Diterima", mail.body); err != nil {
				log.Printf("[WARN] send approval email: %v", err)
			}
		}(*welcome)
	}

	return result, nil
}

type newAccountMail struct{ to, body string }

// hireApplicant creates the account, employee record and leave balance.
func hireApplicant(tx *gorm.DB, actorUserID uuid.UUID, applicant models.Applicant, req *dto.ApprovalApplicantRequest) (*newAccountMail, error) {
	companyID := applicant.CompanyProfileID

	roleID, err := uuid.Parse(req.RoleID)
	if err != nil {
		return nil, fmt.Errorf("%w: roleId is required to approve an applicant", ErrInvalidApproval)
	}
	role, permissions, err := roleWithPermissions(tx, roleID, companyID)
	if err != nil {
		return nil, err
	}
	if role.ID == uuid.Nil {
		return nil, fmt.Errorf("%w: role not found", ErrInvalidApproval)
	}
	if err := requireGrants(tx, actorUserID, companyID, permissions); err != nil {
		return nil, err
	}

	departmentID, err := companyReference(tx, &models.Department{}, req.DepartmentID, companyID, "department")
	if err != nil {
		return nil, err
	}
	positionID, err := companyReference(tx, &models.Position{}, req.PositionID, companyID, "position")
	if err != nil {
		return nil, err
	}

	email := strings.ToLower(strings.TrimSpace(applicant.Email))
	if email == "" {
		return nil, fmt.Errorf("%w: applicant has no email address", ErrInvalidApproval)
	}
	var existing int64
	if err := tx.Model(&models.User{}).Where("LOWER(email) = ?", email).Count(&existing).Error; err != nil {
		return nil, fmt.Errorf("check existing account: %w", err)
	}
	if existing > 0 {
		return nil, fmt.Errorf("%w: an account with this email already exists", ErrApplicantProcessed)
	}

	password, err := utils.GeneratePassword(10)
	if err != nil {
		return nil, fmt.Errorf("failed generate password: %w", err)
	}
	passwordHash, err := utils.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("failed hash generated password: %w", err)
	}

	now := time.Now()
	user := models.User{ID: uuid.New(), CompanyProfileID: &companyID, Email: email, Password: passwordHash, CreatedAt: now, UpdatedAt: now}
	if err := tx.Create(&user).Error; err != nil {
		return nil, fmt.Errorf("failed to create new user: %w", err)
	}
	employee := models.Employee{
		ID:               uuid.New(),
		UserID:           user.ID,
		CompanyProfileID: companyID,
		RoleID:           role.ID,
		DepartmentID:     departmentID,
		PositionID:       positionID,
		FullName:         applicant.FullName,
		PhoneNumber:      &applicant.PhoneNumber,
		Address:          &applicant.Address,
		Status:           "active",
		JoinedDate:       &now,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := tx.Create(&employee).Error; err != nil {
		return nil, fmt.Errorf("failed to create employee record: %w", err)
	}
	if err := utils.CreateLeaveTicket(tx, companyID, employee.ID, utils.DefaultLeaveQuota); err != nil {
		return nil, err
	}

	// The template escapes the applicant's input.
	return &newAccountMail{to: email, body: utils.GenerateEmployeeEmail(applicant.FullName, email, password)}, nil
}

// companyReference parses an optional ID and checks that it belongs to the company.
func companyReference(tx *gorm.DB, model any, value string, companyID uuid.UUID, name string) (*uuid.UUID, error) {
	if value == "" {
		return nil, nil
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid %s ID", ErrInvalidApproval, name)
	}
	var count int64
	if err := tx.Model(model).Where("id = ? AND company_profile_id = ?", id, companyID).Count(&count).Error; err != nil {
		return nil, fmt.Errorf("check %s: %w", name, err)
	}
	if count == 0 {
		return nil, fmt.Errorf("%w: %s not found", ErrInvalidApproval, name)
	}
	return &id, nil
}

func (s *ApplicantManagementService) DataApplicant(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataApplicant, error) {
	var applicants []models.Applicant
	var payloads []dto.ApplicantPayload

	if err := s.DB.WithContext(ctx).
		Scopes(utils.Paginate(ctx)).Where("company_profile_id = ?", companyProfileID).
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
