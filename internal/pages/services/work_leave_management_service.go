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
	"gorm.io/gorm/clause"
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

var (
	ErrInvalidStatus        = errors.New("invalid status")
	ErrRejectWithoutReason  = errors.New("reject reason required")
	ErrSelfApproval         = errors.New("cannot approve your own leave")
	ErrInsufficientLevel    = errors.New("approver does not have sufficient authority")
	ErrLeaveBalanceNotFound = errors.New("leave balance not found")
	ErrLeaveQuotaExceeded   = errors.New("leave quota exceeded")

	// Names used by the handler; the same values, so errors.Is matches.
	ErrRejectReasonRequired  = ErrRejectWithoutReason
	ErrInsufficientAuthority = ErrInsufficientLevel
	ErrLeaveBalanceExhausted = ErrLeaveQuotaExceeded
)

// canDecideLeave allows administrators, or a manager ranked above the requester.
func canDecideLeave(approver, requester *models.Employee) bool {
	if isAdminEmployee(approver) {
		return true
	}
	if approver.Position == nil || !approver.Position.IsManagerial {
		return false
	}
	requesterLevel := 0
	if requester.Position != nil {
		requesterLevel = requester.Position.Level
	}
	return approver.Position.Level > requesterLevel
}

func (s *WorkLeaveManagementService) ApproveWorkLeave(userID, employeeID, companyProfileID, workLeaveID uuid.UUID, req dto.ApproveWorkLeaveRequest, ipAddress string) (*dto.WorkLeavePayload, error) {
	if req.Status != "approved" && req.Status != "rejected" {
		return nil, ErrInvalidStatus
	}
	if req.Status == "rejected" && strings.TrimSpace(req.ReasonRejection) == "" {
		return nil, ErrRejectWithoutReason
	}

	var (
		workLeave models.WorkLeave
		employee  models.Employee
		approver  *models.Employee
		totalDay  int
	)
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		// Locked so that two decisions on the same request cannot both pass.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND company_profile_id = ?", workLeaveID, companyProfileID).
			First(&workLeave).Error; err != nil {
			return err
		}
		if !strings.EqualFold(workLeave.Status, "pending") {
			return ErrLeaveNotPending
		}

		var err error
		approver, err = loadApprover(tx, userID, companyProfileID)
		if err != nil {
			return err
		}
		if err := tx.Preload("Position").
			Where("id = ? AND company_profile_id = ?", workLeave.EmployeeID, companyProfileID).
			First(&employee).Error; err != nil {
			return err
		}
		if approver.ID == employee.ID {
			return ErrSelfApproval
		}
		if !canDecideLeave(approver, &employee) {
			return ErrInsufficientAuthority
		}

		totalDay = calendarDays(workLeave.StartDate, workLeave.EndDate)
		if req.Status == "approved" {
			var balance models.LeaveBalance
			if err := tx.Where("employee_id = ? AND year = ?", employee.ID, workLeave.StartDate.Year()).
				First(&balance).Error; err != nil {
				return ErrLeaveBalanceNotFound
			}
			// One conditional update, so the quota holds under concurrency.
			result := tx.Model(&models.LeaveBalance{}).
				Where("id = ? AND used + ? <= max_quantity", balance.ID, totalDay).
				Updates(map[string]any{"used": gorm.Expr("used + ?", totalDay), "updated_at": time.Now()})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return ErrLeaveQuotaExceeded
			}
		}

		result := tx.Model(&models.WorkLeave{}).
			Where("id = ? AND LOWER(status) = ?", workLeave.ID, "pending").
			Updates(map[string]any{
				"status":           req.Status,
				"approved_by":      approver.ID,
				"reason_rejection": req.ReasonRejection,
				"updated_at":       time.Now(),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrLeaveNotPending
		}
		workLeave.Status = req.Status
		workLeave.ReasonRejection = req.ReasonRejection
		return nil
	})
	if err != nil {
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
