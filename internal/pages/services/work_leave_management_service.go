package services

import (
	"context"
	"errors"
	"fmt"
	"humadify/config"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WorkLeaveManagementServiceInterface interface {
	AutoCompleteFinishedLeaves() error
	ApproveWorkLeave(userID, employeeID, companyProfileID, workLeaveID uuid.UUID, req dto.ApproveWorkLeaveRequest, ipAddress string) (*dto.WorkLeavePayload, error)
	DataWorkLeave(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataWorkLeave, error)
	DetailWorkLeave(ctx context.Context, companyProfileID, workLeaveID uuid.UUID) (*dto.WorkLeavePayload, error)
}

type WorkLeaveManagementService struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func NewWorkLeaveManagementService(db *gorm.DB, cfg *config.Config) WorkLeaveManagementServiceInterface {
	return &WorkLeaveManagementService{
		DB:  db,
		Cfg: cfg,
	}
}

func (s *WorkLeaveManagementService) AutoCompleteFinishedLeaves() error {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(loc)

	return s.DB.Transaction(func(tx *gorm.DB) error {
		var workLeaves []models.WorkLeave

		if err := tx.
			Where("status = ? AND end_date < ?", "approved", now).
			Find(&workLeaves).Error; err != nil {
			return fmt.Errorf("failed to fetch approved leaves: %w", err)
		}

		for _, leave := range workLeaves {
			leave.Status = "Completed"
			leave.UpdatedAt = now

			if err := tx.Save(&leave).Error; err != nil {
				return fmt.Errorf("failed to update leave %s: %w", leave.ID, err)
			}

			var approverID uuid.UUID
			if leave.ApprovedBy != nil {
				approverID = *leave.ApprovedBy
			} else {
				approverID = uuid.Nil
			}

			if err := utils.LogAction(
				tx,
				approverID,
				leave.CompanyProfileID,
				fmt.Sprintf("Auto-completed leave for employee %s", leave.EmployeeID),
				"system",
			); err != nil {
				return fmt.Errorf("failed to log auto-complete: %w", err)
			}
		}

		return nil
	})
}

var (
	ErrInvalidStatus         = errors.New("invalid status")
	ErrRejectWithoutReason   = errors.New("reject reason required")
	ErrSelfApproval          = errors.New("cannot approve your own leave")
	ErrInsufficientLevel     = errors.New("approver does not have sufficient authority")
	ErrLeaveBalanceNotFound  = errors.New("leave balance not found")
	ErrLeaveQuotaExceeded    = errors.New("leave quota exceeded")
	ErrRejectReasonRequired  = errors.New("reject reason required")
	ErrInsufficientAuthority = errors.New("insufficient authority")
	ErrLeaveBalanceExhausted = errors.New("leave balance exhausted")
)

func (s *WorkLeaveManagementService) ApproveWorkLeave(userID, employeeID, companyProfileID, workLeaveID uuid.UUID, req dto.ApproveWorkLeaveRequest, ipAddress string) (*dto.WorkLeavePayload, error) {

	tx := s.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// ===== VALIDATION =====
	if req.Status != "approved" && req.Status != "rejected" {
		tx.Rollback()
		return nil, ErrInvalidStatus
	}

	if req.Status == "rejected" && strings.TrimSpace(req.ReasonRejection) == "" {
		tx.Rollback()
		return nil, ErrRejectWithoutReason
	}

	// ===== FETCH WORK LEAVE =====
	var workLeave models.WorkLeave
	if err := tx.
		Where("id = ? AND company_profile_id = ?", workLeaveID, companyProfileID).
		First(&workLeave).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	var approver models.Employee
	if err := tx.Preload("Position").
		Where("user_id = ?", userID).
		First(&approver).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	var employee models.Employee
	if err := tx.Preload("Position").
		Where("id = ?", workLeave.EmployeeID).
		First(&employee).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if approver.ID == employee.ID {
		tx.Rollback()
		return nil, ErrSelfApproval
	}

	if !approver.Position.IsManagerial ||
		approver.Position.Level <= employee.Position.Level {
		tx.Rollback()
		return nil, ErrInsufficientLevel
	}

	totalDay := int(workLeave.EndDate.Sub(workLeave.StartDate).Hours()/24) + 1
	year := workLeave.StartDate.Year()

	if req.Status == "approved" {
		var leaveBalance models.LeaveBalance
		if err := tx.
			Where("employee_id = ? AND year = ?", employee.ID, year).
			First(&leaveBalance).Error; err != nil {
			tx.Rollback()
			return nil, ErrLeaveBalanceNotFound
		}

		if leaveBalance.Used+totalDay > leaveBalance.MaxQuantity {
			tx.Rollback()
			return nil, ErrLeaveQuotaExceeded
		}

		leaveBalance.Used += totalDay
		if err := tx.Save(&leaveBalance).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	workLeave.Status = req.Status
	workLeave.ApprovedBy = &approver.ID
	workLeave.ReasonRejection = req.ReasonRejection

	if err := tx.Save(&workLeave).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	fileURL := ""
	if workLeave.Files != "" {
		if url, err := utils.GeneratePresignedURL(
			context.Background(),
			workLeave.Files,
			24*time.Hour,
		); err == nil {
			fileURL = url
		}
	}

	return &dto.WorkLeavePayload{
		ID:               workLeave.ID.String(),
		EmployeeID:       employee.ID.String(),
		CompanyProfileID: companyProfileID.String(),
		EmployeeName:     employee.FullName,
		LeaveType:        workLeave.Type,
		StartDate:        workLeave.StartDate.Format("2006-01-02"),
		EndDate:          workLeave.EndDate.Format("2006-01-02"),
		TotalDay:         totalDay,
		Reason:           workLeave.Reason,
		Status:           workLeave.Status,
		ApprovedByName:   approver.FullName,
		ReasonRejection:  workLeave.ReasonRejection,
		IsAutoGenerated:  workLeave.IsAutoGenerated,
		Files:            fileURL,
		CreatedAt:        workLeave.CreatedAt.Format(time.RFC3339),
	}, nil
}

func (s *WorkLeaveManagementService) DataWorkLeave(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataWorkLeave, error) {

	var workLeaves []models.WorkLeave

	if err := s.DB.
		Preload("LeaveBalance").
		Preload("Employee").
		Preload("Approver").
		Where("company_profile_id = ?", companyProfileID).
		Order("created_at DESC").
		Find(&workLeaves).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch work leaves: %w", err)
	}

	var data []dto.WorkLeavePayload

	for _, wl := range workLeaves {
		var fileURL string
		if wl.Files != "" {
			url, err := utils.GeneratePresignedURL(context.Background(), wl.Files, 24*time.Hour)
			if err != nil {
				return nil, fmt.Errorf("failed to generate presigned URL for file: %w", err)
			}
			fileURL = url
		}

		var approvedByName string
		if wl.Approver != nil {
			approvedByName = wl.Approver.FullName
		}

		var used, maxQty int
		if wl.LeaveBalance != nil {
			used = wl.LeaveBalance.Used
			maxQty = wl.LeaveBalance.MaxQuantity
		}

		employeeName := ""
		if wl.Employee != nil {
			employeeName = wl.Employee.FullName
		}

		data = append(data, dto.WorkLeavePayload{
			ID:               wl.ID.String(),
			EmployeeID:       wl.EmployeeID.String(),
			CompanyProfileID: wl.CompanyProfileID.String(),
			EmployeeName:     employeeName,
			LeaveType:        wl.Type,
			StartDate:        wl.StartDate.Format("2006-01-02"),
			EndDate:          wl.EndDate.Format("2006-01-02"),
			Used:             used,
			MaxQuantity:      maxQty,
			TotalDay:         wl.TotalDay,
			Reason:           wl.Reason,
			Status:           wl.Status,
			ApprovedByName:   approvedByName,
			ReasonRejection:  wl.ReasonRejection,
			IsAutoGenerated:  wl.IsAutoGenerated,
			Files:            fileURL,
			CreatedAt:        wl.CreatedAt.Format(time.RFC3339),
		})
	}

	resp := &dto.DataWorkLeave{
		Count: len(data),
		Data:  data,
	}

	return resp, nil
}

func (s *WorkLeaveManagementService) DetailWorkLeave(ctx context.Context, companyProfileID, workLeaveID uuid.UUID) (*dto.WorkLeavePayload, error) {
	var wl models.WorkLeave

	if err := s.DB.
		Preload("LeaveBalance").
		Preload("Employee").
		Preload("Approver").
		Where("id = ? AND company_profile_id = ?", workLeaveID, companyProfileID).
		First(&wl).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("work leave not found")
		}
		return nil, fmt.Errorf("failed to fetch work leave detail: %w", err)
	}

	var fileURL string
	if wl.Files != "" {
		url, err := utils.GeneratePresignedURL(context.Background(), wl.Files, 24*time.Hour)
		if err != nil {
			return nil, fmt.Errorf("failed to generate presigned URL for file: %w", err)
		}
		fileURL = url
	}

	var approvedByName string
	if wl.Approver != nil {
		approvedByName = wl.Approver.FullName
	}

	var used, maxQty int
	if wl.LeaveBalance != nil {
		used = wl.LeaveBalance.Used
		maxQty = wl.LeaveBalance.MaxQuantity
	}

	employeeName := ""
	if wl.Employee != nil {
		employeeName = wl.Employee.FullName
	}

	payload := dto.WorkLeavePayload{
		ID:               wl.ID.String(),
		EmployeeID:       wl.EmployeeID.String(),
		CompanyProfileID: wl.CompanyProfileID.String(),
		EmployeeName:     employeeName,
		LeaveType:        wl.Type,
		StartDate:        wl.StartDate.Format("2006-01-02"),
		EndDate:          wl.EndDate.Format("2006-01-02"),
		Used:             used,
		MaxQuantity:      maxQty,
		TotalDay:         wl.TotalDay,
		Reason:           wl.Reason,
		Status:           wl.Status,
		ApprovedByName:   approvedByName,
		ReasonRejection:  wl.ReasonRejection,
		IsAutoGenerated:  wl.IsAutoGenerated,
		Files:            fileURL,
		CreatedAt:        wl.CreatedAt.Format(time.RFC3339),
	}

	return &payload, nil
}
