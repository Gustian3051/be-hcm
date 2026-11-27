package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AssignShiftServiceInterface interface {
	AssignShiftToEmployees(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.AssignShiftRequest, ipAddress string) (*dto.AssignShiftData, error)
	SwitchShiftForEmployees(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.SwitchShiftRequest, ipAddress string) (*dto.AssignShiftData, error)
	RemoveEmployeeFromShift(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.RemoveShiftRequest, ipAddress string) (*dto.AssignShiftData, error)
	GetAllShiftAssignments(ctx context.Context, companyProfileID uuid.UUID) (*dto.AssignShiftData, error)
}

type AssignShiftService struct {
	DB *gorm.DB
}

func NewAssignShiftService(db *gorm.DB) AssignShiftServiceInterface {
	return &AssignShiftService{
		DB: db,
	}
}

func (s *AssignShiftService) AssignShiftToEmployees(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.AssignShiftRequest, ipAddress string) (*dto.AssignShiftData, error) {

	now := time.Now()
	result := dto.AssignShiftData{
		Data: []dto.AssignShiftInfo{},
	}

	txErr := s.DB.Transaction(func(tx *gorm.DB) error {

		shiftID, err := uuid.Parse(req.ShiftID)
		if err != nil {
			return fmt.Errorf("invalid shift ID: %w", err)
		}

		var shift models.Shift
		if err := tx.Where("id = ? AND company_profile_id = ?", shiftID, companyProfileID).
			First(&shift).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("shift not found")
			}
			return err
		}

		empIDs := make([]uuid.UUID, 0, len(req.EmployeeIDs))
		for _, idStr := range req.EmployeeIDs {
			id, err := uuid.Parse(idStr)
			if err != nil {
				return fmt.Errorf("invalid employee ID: %s", idStr)
			}
			empIDs = append(empIDs, id)
		}

		var employees []models.Employee
		if err := tx.
			Where("id IN (?) AND company_profile_id = ?", empIDs, companyProfileID).
			Find(&employees).Error; err != nil {

			return fmt.Errorf("failed to fetch employees: %w", err)
		}

		if len(employees) == 0 {
			return fmt.Errorf("no employees found")
		}

		for _, emp := range employees {
			if err := replaceActiveShift(tx, emp.ID, companyProfileID, &shift.ID, now); err != nil {
				return fmt.Errorf("failed to replace shift for %s: %w", emp.FullName, err)
			}

			newAssign := models.ShiftAssignment{
				ID:               uuid.New(),
				EmployeeID:       emp.ID,
				ShiftID:          shift.ID,
				CompanyProfileID: companyProfileID,
				IsActive:         true,
				CreatedAt:        now,
				UpdatedAt:        now,
			}

			if err := tx.Create(&newAssign).Error; err != nil {
				return fmt.Errorf("failed to create assignment for %s: %w", emp.FullName, err)
			}

			pictureURL := ""
			if emp.Picture != nil {
				if url, err := utils.GeneratePresignedURL(ctx, *emp.Picture, 15*time.Minute); err == nil {
					pictureURL = url
				}
			}

			result.Data = append(result.Data, dto.AssignShiftInfo{
				ID:              newAssign.ID.String(),
				EmployeeID:      emp.ID.String(),
				ShiftID:         shift.ID.String(),
				IDCardNumber:    helpers.DerefString(emp.IDCardNumber),
				EmployeeName:    emp.FullName,
				EmployeePicture: pictureURL,
				ShiftName:       shift.ShiftName,
				IsActive:        true,
			})
		}

		if err := utils.LogAction(
			tx,
			userID,
			companyProfileID,
			fmt.Sprintf("Assigned shift '%s' to %d employees", shift.ShiftName, len(employees)),
			ipAddress,
		); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})

	if txErr != nil {
		return nil, txErr
	}

	result.Count = len(result.Data)
	return &result, nil
}

func (s *AssignShiftService) SwitchShiftForEmployees(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.SwitchShiftRequest, ipAddress string) (*dto.AssignShiftData, error) {

	now := time.Now()
	result := dto.AssignShiftData{
		Data: []dto.AssignShiftInfo{},
	}

	txErr := s.DB.Transaction(func(tx *gorm.DB) error {

		fromShiftID, err := uuid.Parse(req.FromShiftID)
		if err != nil {
			return fmt.Errorf("invalid fromShiftID: %w", err)
		}

		toShiftID, err := uuid.Parse(req.ToShiftID)
		if err != nil {
			return fmt.Errorf("invalid toShiftID: %w", err)
		}

		if fromShiftID == toShiftID {
			return fmt.Errorf("fromShiftID and toShiftID cannot be the same")
		}

		var fromShift, toShift models.Shift

		if err := tx.Where("id = ? AND company_profile_id = ?", fromShiftID, companyProfileID).
			First(&fromShift).Error; err != nil {
			return fmt.Errorf("source shift not found")
		}

		if err := tx.Where("id = ? AND company_profile_id = ?", toShiftID, companyProfileID).
			First(&toShift).Error; err != nil {
			return fmt.Errorf("target shift not found")
		}

		empIDs := make([]uuid.UUID, 0, len(req.EmployeeIDs))
		for _, idStr := range req.EmployeeIDs {
			id, err := uuid.Parse(idStr)
			if err != nil {
				return fmt.Errorf("invalid employee ID: %s", idStr)
			}
			empIDs = append(empIDs, id)
		}

		var employees []models.Employee
		if err := tx.
			Where("id IN (?) AND company_profile_id = ?", empIDs, companyProfileID).
			Find(&employees).Error; err != nil {

			return fmt.Errorf("failed to fetch employees: %w", err)
		}

		if len(employees) == 0 {
			return fmt.Errorf("no employees found")
		}

		for _, emp := range employees {

			var activeOldAssign models.ShiftAssignment
			err := tx.
				Where(`employee_id = ? AND company_profile_id = ? AND shift_id = ? AND is_active = TRUE`,
					emp.ID, companyProfileID, fromShiftID).
				First(&activeOldAssign).Error

			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("employee %s is not assigned to the source shift", emp.FullName)
				}
				return err
			}

			if err := replaceActiveShift(tx, emp.ID, companyProfileID, &toShiftID, now); err != nil {
				return fmt.Errorf("failed to replace shift for %s: %w", emp.FullName, err)
			}

			newAssign := models.ShiftAssignment{
				ID:               uuid.New(),
				EmployeeID:       emp.ID,
				ShiftID:          toShiftID,
				CompanyProfileID: companyProfileID,
				IsActive:         true,
				CreatedAt:        now,
				UpdatedAt:        now,
			}

			if err := tx.Create(&newAssign).Error; err != nil {
				return fmt.Errorf("failed to assign new shift for %s: %w", emp.FullName, err)
			}

			pictureURL := ""
			if emp.Picture != nil {
				if url, err := utils.GeneratePresignedURL(ctx, *emp.Picture, 15*time.Minute); err == nil {
					pictureURL = url
				}
			}

			result.Data = append(result.Data, dto.AssignShiftInfo{
				ID:              newAssign.ID.String(),
				EmployeeID:      emp.ID.String(),
				ShiftID:         toShiftID.String(),
				IDCardNumber:    helpers.DerefString(emp.IDCardNumber),
				EmployeeName:    emp.FullName,
				EmployeePicture: pictureURL,
				ShiftName:       toShift.ShiftName,
				IsActive:        true,
			})
		}

		if err := utils.LogAction(
			tx,
			userID,
			companyProfileID,
			fmt.Sprintf("Switched shift from '%s' to '%s' for %d employees",
				fromShift.ShiftName,
				toShift.ShiftName,
				len(employees),
			),
			ipAddress,
		); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})

	if txErr != nil {
		return nil, txErr
	}

	result.Count = len(result.Data)
	return &result, nil
}

func (s *AssignShiftService) RemoveEmployeeFromShift(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.RemoveShiftRequest, ipAddress string) (*dto.AssignShiftData, error) {

	now := time.Now()

	result := dto.AssignShiftData{
		Data: []dto.AssignShiftInfo{},
	}

	shiftID, err := uuid.Parse(req.ShiftID)
	if err != nil {
		return nil, fmt.Errorf("invalid shift ID: %w", err)
	}

	txErr := s.DB.Transaction(func(tx *gorm.DB) error {

		empIDs := make([]uuid.UUID, 0, len(req.EmployeeIDs))
		for _, idStr := range req.EmployeeIDs {
			id, err := uuid.Parse(idStr)
			if err != nil {
				return fmt.Errorf("invalid employee ID: %s", idStr)
			}
			empIDs = append(empIDs, id)
		}

		var employees []models.Employee
		if err := tx.Where("id IN ? AND company_profile_id = ?", empIDs, companyProfileID).
			Find(&employees).Error; err != nil {

			return fmt.Errorf("failed to fetch employees: %w", err)
		}

		if len(employees) == 0 {
			return fmt.Errorf("no employees found")
		}

		for _, emp := range employees {

			var active models.ShiftAssignment
			err := tx.
				Preload("Shift").
				Where("employee_id = ? AND company_profile_id = ? AND shift_id = ? AND is_active = TRUE",
					emp.ID, companyProfileID, shiftID).
				First(&active).Error

			if errors.Is(err, gorm.ErrRecordNotFound) {
				result.Data = append(result.Data, dto.AssignShiftInfo{
					ID:           "",
					EmployeeID:   emp.ID.String(),
					IDCardNumber: helpers.DerefString(emp.IDCardNumber),
					EmployeeName: emp.FullName,
					ShiftName:    "",
					IsActive:     false,
				})
				continue
			}

			if err != nil {
				return fmt.Errorf("failed to fetch active shift for %s: %w", emp.FullName, err)
			}

			if err := tx.Model(&models.ShiftAssignment{}).
				Where("id = ?", active.ID).
				Updates(map[string]any{
					"is_active":  false,
					"updated_at": now,
				}).Error; err != nil {

				return fmt.Errorf("failed to deactivate shift for %s: %w", emp.FullName, err)
			}

			if err := tx.Model(&models.Employee{}).
				Where("id = ? AND shift_id = ?", emp.ID, shiftID).
				Update("shift_id", nil).Error; err != nil {

				return fmt.Errorf("failed to clear shift for %s: %w", emp.FullName, err)
			}

			pictureURL := ""
			if emp.Picture != nil {
				if url, err := utils.GeneratePresignedURL(ctx, *emp.Picture, 15*time.Minute); err == nil {
					pictureURL = url
				}
			}

			shiftName := ""
			shiftID := ""
			if active.Shift != nil {
				shiftName = active.Shift.ShiftName
				shiftID = active.ShiftID.String()
			}

			result.Data = append(result.Data, dto.AssignShiftInfo{
				ID:              active.ID.String(),
				EmployeeID:      emp.ID.String(),
				ShiftID:         shiftID,
				IDCardNumber:    helpers.DerefString(emp.IDCardNumber),
				EmployeeName:    emp.FullName,
				EmployeePicture: pictureURL,
				ShiftName:       shiftName,
				IsActive:        false,
			})
		}

		if err := utils.LogAction(
			tx,
			userID,
			companyProfileID,
			fmt.Sprintf("Removed shift assignment from %d employees", len(employees)),
			ipAddress,
		); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})

	if txErr != nil {
		return nil, txErr
	}

	result.Count = len(result.Data)
	return &result, nil
}

func (s *AssignShiftService) GetAllShiftAssignments(ctx context.Context, companyProfileID uuid.UUID) (*dto.AssignShiftData, error) {

	result := dto.AssignShiftData{
		Data: []dto.AssignShiftInfo{},
	}
	var assignments []models.ShiftAssignment
	var total int64

	err := s.DB.
		Preload("Employee").
		Preload("Shift").
		Where("company_profile_id = ?", companyProfileID).
		Order("created_at DESC").
		Scopes(utils.Paginate(ctx)).
		Find(&assignments).Error

	if err != nil {
		return nil, fmt.Errorf("failed to fetch shift assignments: %w", err)
	}

	s.DB.Model(&models.ShiftAssignment{}).
		Where("company_profile_id = ?", companyProfileID).
		Count(&total)

	for _, a := range assignments {
		pictureURL, idCardNumber, employeeName, shiftName := "", "", "", ""
		if a.Employee != nil {
			idCardNumber = helpers.DerefString(a.Employee.IDCardNumber)
			employeeName = a.Employee.FullName
			if a.Employee.Picture != nil {
				if url, err := utils.GeneratePresignedURL(ctx, *a.Employee.Picture, 15*time.Minute); err == nil {
					pictureURL = url
				}
			}
		}
		if a.Shift != nil {
			shiftName = a.Shift.ShiftName
		}

		result.Data = append(result.Data, dto.AssignShiftInfo{
			ID:              a.ID.String(),
			EmployeeID:      a.EmployeeID.String(),
			ShiftID:         a.ShiftID.String(),
			IDCardNumber:    idCardNumber,
			EmployeeName:    employeeName,
			EmployeePicture: pictureURL,
			ShiftName:       shiftName,
			IsActive:        a.IsActive,
		})
	}

	result.Count = int(total)
	return &result, nil
}

// replaceActiveShift ends the current assignments and records the new shift on
// the employee, so that only one shift is ever active.
func replaceActiveShift(tx *gorm.DB, employeeID, companyID uuid.UUID, shiftID *uuid.UUID, now time.Time) error {
	if err := tx.Model(&models.ShiftAssignment{}).
		Where("employee_id = ? AND company_profile_id = ? AND is_active = ?", employeeID, companyID, true).
		Updates(map[string]any{"is_active": false, "updated_at": now}).Error; err != nil {
		return err
	}
	return tx.Model(&models.Employee{}).Where("id = ?", employeeID).Update("shift_id", shiftID).Error
}
