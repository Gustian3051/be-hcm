package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CancelWorkLeave withdraws a request of the employee that is still pending.
func (s *WorkLeaveService) CancelWorkLeave(ctx context.Context, userID, employeeID, companyProfileID, workLeaveID uuid.UUID, ipAddress string) error {
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var leave models.WorkLeave
		err := tx.Where("id = ? AND employee_id = ? AND company_profile_id = ?", workLeaveID, employeeID, companyProfileID).
			First(&leave).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return invalidInput("leave request not found")
		}
		if err != nil {
			return fmt.Errorf("find leave request: %w", err)
		}
		if !strings.EqualFold(leave.Status, "pending") {
			return ErrLeaveNotPending
		}

		result := tx.Model(&models.WorkLeave{}).
			Where("id = ? AND LOWER(status) = ?", leave.ID, "pending").
			Updates(map[string]any{"status": "cancelled", "updated_at": time.Now()})
		if result.Error != nil {
			return fmt.Errorf("cancel leave request: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return ErrLeaveNotPending
		}
		return utils.LogAction(tx, userID, companyProfileID, "cancel work leave", ipAddress)
	})
}

// AutoCompleteFinishedLeaves marks approved leave whose last day has passed.
func (s *WorkLeaveManagementService) AutoCompleteFinishedLeaves() error {
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return fmt.Errorf("load timezone: %w", err)
	}
	today := dateOnly(time.Now().In(location))
	if err := s.DB.Model(&models.WorkLeave{}).
		Where("LOWER(status) = ? AND end_date < ?", "approved", today).
		Updates(map[string]any{"status": "Completed", "updated_at": time.Now()}).Error; err != nil {
		return fmt.Errorf("complete finished leave: %w", err)
	}
	return nil
}
