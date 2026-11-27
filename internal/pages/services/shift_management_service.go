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

type ShiftServiceInterface interface {
	GetWorkDays(ctx context.Context, userID, companyProfileID uuid.UUID) (*dto.WorkDayData, error)
	CreateShift(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.ShiftRequest, ipAddress string) (*dto.ShiftInfo, error)
	DeleteShift(userID, companyProfileID, shiftID uuid.UUID, ipAddress string) error
	DataShift(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataShift, error)

	GetRollingShiftRules(ctx context.Context, companyProfileID uuid.UUID) ([]dto.RollingShiftRuleInfo, error)
	CreateRollingShiftRule(userID, companyProfileID uuid.UUID, req dto.RollingShiftRuleRequest, ipAddress string) (*dto.RollingShiftRuleInfo, error)
	UpdateRollingShiftRule(userID, ruleID, companyProfileID uuid.UUID, req dto.RollingShiftRuleRequest, ipAddress string) (*dto.RollingShiftRuleInfo, error)
	DeleteRollingShiftRule(userID, ruleID, companyProfileID uuid.UUID, ipAddress string) error
}

type ShiftService struct {
	DB *gorm.DB
}

func NewShiftService(db *gorm.DB) ShiftServiceInterface {
	return &ShiftService{
		DB: db,
	}
}

func (s *ShiftService) GetWorkDays(ctx context.Context, userID, companyProfileID uuid.UUID) (*dto.WorkDayData, error) {
	var workDays []models.WorkDay

	if err := s.DB.WithContext(ctx).
		Where("company_profile_id = ?", companyProfileID).
		Order("created_at ASC").
		Find(&workDays).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch work days: %w", err)
	}

	result := make([]dto.WorkDaySimple, 0, len(workDays))
	for _, wd := range workDays {
		result = append(result, dto.WorkDaySimple{
			ID:   wd.ID.String(),
			Name: wd.Name,
		})
	}

	return &dto.WorkDayData{
		Count: len(result),
		Data:  result,
	}, nil
}

func (s *ShiftService) CreateShift(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.ShiftRequest, ipAddress string) (*dto.ShiftInfo, error) {

	dateStart, err := time.Parse("2006-01-02", req.DateStart)
	if err != nil {
		return nil, fmt.Errorf("invalid dateStart format")
	}

	dateEnd, err := time.Parse("2006-01-02", req.DateEnd)
	if err != nil {
		return nil, fmt.Errorf("invalid dateEnd format")
	}

	loc, _ := time.LoadLocation("Asia/Jakarta")

	fmt.Println("Parsing shiftStart:", req.DateStart+" "+req.ShiftStartTime)
	shiftStart, err := time.ParseInLocation("2006-01-02 15:04", req.DateStart+" "+req.ShiftStartTime, loc)
	if err != nil {
		return nil, fmt.Errorf("invalid shiftStartTime format: %w", err)
	}

	shiftEnd, err := time.ParseInLocation("2006-01-02 15:04", req.DateStart+" "+req.ShiftEndTime, loc)
	if err != nil {
		return nil, fmt.Errorf("invalid shiftEndTime format: %w", err)
	}

	if dateEnd.Before(dateStart) {
		return nil, invalidInput("dateEnd must not be before dateStart")
	}

	var response dto.ShiftInfo

	err = s.DB.Transaction(func(tx *gorm.DB) error {

		var exists models.Shift
		if err := tx.Where("shift_name = ? AND company_profile_id = ?", req.ShiftName, companyProfileID).
			First(&exists).Error; err == nil {
			return fmt.Errorf("shift '%s' already exists", req.ShiftName)
		}

		workDayIDs, err := companyIDs(tx, &models.WorkDay{}, req.WorkDayIDs, companyProfileID, "work day")
		if err != nil {
			return err
		}

		shift := models.Shift{
			ID:               uuid.New(),
			CompanyProfileID: companyProfileID,
			ShiftName:        req.ShiftName,
			DateStart:        dateStart,
			DateEnd:          dateEnd,
			ShiftStartTime:   shiftStart,
			ShiftEndTime:     shiftEnd,
			IsNightShift:     req.IsNightShift,
			IsActive:         req.IsActive,
			CreatedAt:        time.Now().In(loc),
			UpdatedAt:        time.Now().In(loc),
		}

		if err := tx.Create(&shift).Error; err != nil {
			return err
		}

		if len(req.WorkDayIDs) > 0 {
			var workdays []models.WorkDay
			if err := tx.Where("id IN ?", workDayIDs).
				Find(&workdays).Error; err != nil {
				return fmt.Errorf("work days not found: %w", err)
			}

			if err := tx.Model(&shift).Association("WorkDays").Replace(&workdays); err != nil {
				return err
			}
		}

		if err := utils.LogAction(
			tx, userID, companyProfileID,
			fmt.Sprintf("Buat shift %s", shift.ShiftName),
			ipAddress,
		); err != nil {
			return err
		}

		dayList := make([]dto.WorkDaySimple, 0)
		for _, d := range shift.WorkDays {
			dayList = append(dayList, dto.WorkDaySimple{
				ID:   d.ID.String(),
				Name: d.Name,
			})
		}

		response = dto.ShiftInfo{
			ID:             shift.ID.String(),
			ShiftName:      shift.ShiftName,
			WorkDays:       dayList,
			DateStart:      helpers.DateFormat(shift.DateStart),
			DateEnd:        helpers.DateFormat(shift.DateEnd),
			ShiftStartTime: shift.ShiftStartTime.Format("15:04"),
			ShiftEndTime:   shift.ShiftEndTime.Format("15:04"),
			IsNightShift:   shift.IsNightShift,
			IsActive:       shift.IsActive,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &response, nil
}

func (s *ShiftService) DeleteShift(userID, companyProfileID, shiftID uuid.UUID, ipAddress string) error {

	return s.DB.Transaction(func(tx *gorm.DB) error {

		var shift models.Shift
		if err := tx.Preload("WorkDays").
			Where("id = ? AND company_profile_id = ?", shiftID, companyProfileID).
			First(&shift).Error; err != nil {
			return fmt.Errorf("shift not found")
		}

		var used int64
		if err := tx.Model(&models.Attendance{}).Where("shift_id = ?", shiftID).Count(&used).Error; err != nil {
			return fmt.Errorf("check attendance: %w", err)
		}
		var patterns int64
		if err := tx.Model(&models.RollingShiftPattern{}).Where("shift_id = ?", shiftID).Count(&patterns).Error; err != nil {
			return fmt.Errorf("check rolling patterns: %w", err)
		}
		if used+patterns > 0 {
			if err := tx.Model(&models.Shift{}).Where("id = ?", shiftID).Update("is_active", false).Error; err != nil {
				return fmt.Errorf("deactivate shift: %w", err)
			}
			if err := tx.Model(&models.ShiftAssignment{}).Where("shift_id = ?", shiftID).Update("is_active", false).Error; err != nil {
				return fmt.Errorf("end shift assignments: %w", err)
			}
			return utils.LogAction(tx, userID, companyProfileID, fmt.Sprintf("Menonaktifkan shift %s", shift.ShiftName), ipAddress)
		}

		if err := tx.Model(&shift).Association("WorkDays").Clear(); err != nil {
			return fmt.Errorf("failed to clear workday relations: %w", err)
		}

		if err := tx.Where("shift_id = ?", shiftID).
			Delete(&models.ShiftAssignment{}).Error; err != nil {
			return fmt.Errorf("failed to delete shift assignments: %w", err)
		}

		if err := tx.Delete(&shift).Error; err != nil {
			return fmt.Errorf("failed to delete shift: %w", err)
		}

		if err := utils.LogAction(
			tx, userID, companyProfileID,
			fmt.Sprintf("Menghapus shift %s", shift.ShiftName),
			ipAddress,
		); err != nil {
			return err
		}

		return nil
	})
}

func (s *ShiftService) DataShift(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataShift, error) {

	var shifts []models.Shift

	if err := s.DB.WithContext(ctx).
		Preload("WorkDays").
		Where("company_profile_id = ?", companyProfileID).
		Find(&shifts).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch shifts: %w", err)
	}

	result := make([]dto.ShiftInfo, 0, len(shifts))

	for _, shift := range shifts {

		workdays := make([]dto.WorkDaySimple, 0)
		for _, wd := range shift.WorkDays {
			workdays = append(workdays, dto.WorkDaySimple{
				ID:   wd.ID.String(),
				Name: wd.Name,
			})
		}

		result = append(result, dto.ShiftInfo{
			ID:             shift.ID.String(),
			ShiftName:      shift.ShiftName,
			WorkDays:       workdays,
			DateStart:      helpers.DateFormat(shift.DateStart),
			DateEnd:        helpers.DateFormat(shift.DateEnd),
			ShiftStartTime: shift.ShiftStartTime.Format("15:04"),
			ShiftEndTime:   shift.ShiftEndTime.Format("15:04"),
			IsNightShift:   shift.IsNightShift,
			IsActive:       shift.IsActive,
		})
	}

	return &dto.DataShift{
		Count: len(result),
		Data:  result,
	}, nil
}

func (s *ShiftService) GetRollingShiftRules(ctx context.Context, companyProfileID uuid.UUID) ([]dto.RollingShiftRuleInfo, error) {
	var rules []models.RollingShiftRule
	if err := s.DB.WithContext(ctx).
		Preload("Patterns.Shift").
		Preload("Department").
		Where("company_profile_id = ?", companyProfileID).
		Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch rolling shift rules: %w", err)
	}

	var result []dto.RollingShiftRuleInfo
	for _, r := range rules {
		var patterns []dto.RollingShiftPatternInfo
		for _, p := range r.Patterns {
			patterns = append(patterns, dto.RollingShiftPatternInfo{
				ID:        p.ID.String(),
				Order:     p.Order,
				ShiftID:   helpers.UuidToString(p.ShiftID),
				ShiftName: p.ShiftName,
				CreatedAt: helpers.DateFormat(p.CreatedAt),
				UpdatedAt: helpers.DateFormat(p.UpdatedAt),
			})
		}

		var depts []dto.DepartmentInfo
		if r.Department != nil {
			depts = append(depts, dto.DepartmentInfo{
				ID:   r.Department.ID.String(),
				Name: r.Department.Name,
			})
		}

		result = append(result, dto.RollingShiftRuleInfo{
			ID:           r.ID.String(),
			Period:       string(r.Period),
			CustomPeriod: r.CustomPeriodDays,
			StartDate:    helpers.DateFormat(r.StartDate),
			Departments:  depts,
			Patterns:     patterns,
		})
	}

	return result, nil
}

func (s *ShiftService) CreateRollingShiftRule(userID, companyProfileID uuid.UUID, req dto.RollingShiftRuleRequest, ipAddress string) (*dto.RollingShiftRuleInfo, error) {
	now := time.Now()

	var ruleInfo dto.RollingShiftRuleInfo
	err := s.DB.Transaction(func(tx *gorm.DB) error {

		var existing int64
		if err := tx.Model(&models.RollingShiftRule{}).
			Where("company_profile_id = ?", companyProfileID).
			Count(&existing).Error; err != nil {
			return fmt.Errorf("check rolling shift rule: %w", err)
		}
		if existing > 0 {
			return fmt.Errorf("rolling shift rule already exists for this company")
		}

		departmentID, err := validateRollingRule(tx, companyProfileID, req)
		if err != nil {
			return err
		}

		rule := models.RollingShiftRule{
			ID:               uuid.New(),
			CompanyProfileID: companyProfileID,
			Period:           models.RollingPeriod(req.Period),
			CustomPeriodDays: req.CustomPeriodDays,
			StartDate:        req.StartDate,
			DepartmentID:     departmentID,
		}

		if err := tx.Create(&rule).Error; err != nil {
			return fmt.Errorf("failed to create rolling shift rule: %w", err)
		}

		for _, p := range req.Patterns {
			var shiftUUID *uuid.UUID
			if p.ShiftID != nil {
				id, err := uuid.Parse(*p.ShiftID)
				if err == nil {
					shiftUUID = &id
				}
			}

			pattern := models.RollingShiftPattern{
				ID:               uuid.New(),
				CompanyProfileID: companyProfileID,
				RuleID:           rule.ID,
				Order:            p.Order,
				ShiftID:          shiftUUID,
				ShiftName:        p.ShiftName,
				CreatedAt:        now,
				UpdatedAt:        now,
			}

			if err := tx.Create(&pattern).Error; err != nil {
				return fmt.Errorf("failed to create rolling shift pattern: %w", err)
			}
		}

		if err := utils.LogAction(tx, userID, companyProfileID, "Create rolling shift rule", ipAddress); err != nil {
			return err
		}

		stored, patterns, departments, err := storedRuleInfo(tx, rule.ID)
		if err != nil {
			return err
		}
		ruleInfo = dto.RollingShiftRuleInfo{
			ID:           stored.ID.String(),
			Period:       req.Period,
			CustomPeriod: req.CustomPeriodDays,
			StartDate:    dateText(stored.StartDate),
			Departments:  departments,
			Patterns:     patterns,
			CreatedAt:    dateText(now),
			UpdatedAt:    dateText(now),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return &ruleInfo, nil
}

func (s *ShiftService) UpdateRollingShiftRule(userID, ruleID, companyProfileID uuid.UUID, req dto.RollingShiftRuleRequest, ipAddress string) (*dto.RollingShiftRuleInfo, error) {
	now := time.Now()
	var rule models.RollingShiftRule

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("Patterns").Where("id = ? AND company_profile_id = ?", ruleID, companyProfileID).First(&rule).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("rolling shift rule not found")
			}
			return err
		}

		departmentID, err := validateRollingRule(tx, companyProfileID, req)
		if err != nil {
			return err
		}
		rule.DepartmentID = departmentID
		rule.Patterns = nil
		rule.Period = models.RollingPeriod(req.Period)
		rule.CustomPeriodDays = req.CustomPeriodDays
		rule.StartDate = req.StartDate

		if err := tx.Save(&rule).Error; err != nil {
			return err
		}

		if err := tx.Where("rule_id = ?", rule.ID).Delete(&models.RollingShiftPattern{}).Error; err != nil {
			return err
		}

		for _, p := range req.Patterns {
			var shiftUUID *uuid.UUID
			if p.ShiftID != nil {
				id, err := uuid.Parse(*p.ShiftID)
				if err == nil {
					shiftUUID = &id
				}
			}

			pattern := models.RollingShiftPattern{
				ID:               uuid.New(),
				CompanyProfileID: companyProfileID,
				RuleID:           rule.ID,
				Order:            p.Order,
				ShiftID:          shiftUUID,
				ShiftName:        p.ShiftName,
				CreatedAt:        now,
				UpdatedAt:        now,
			}

			if err := tx.Create(&pattern).Error; err != nil {
				return fmt.Errorf("failed to create rolling shift pattern: %w", err)
			}
		}

		if err := utils.LogAction(tx, userID, companyProfileID, "Update rolling shift rule", ipAddress); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	stored, patterns, departments, err := storedRuleInfo(s.DB, rule.ID)
	if err != nil {
		return nil, err
	}
	return &dto.RollingShiftRuleInfo{
		ID:           stored.ID.String(),
		Period:       req.Period,
		CustomPeriod: req.CustomPeriodDays,
		StartDate:    dateText(stored.StartDate),
		Departments:  departments,
		Patterns:     patterns,
		CreatedAt:    dateText(now),
		UpdatedAt:    dateText(now),
	}, nil
}

func (s *ShiftService) DeleteRollingShiftRule(userID, ruleID, companyProfileID uuid.UUID, ipAddress string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var rule models.RollingShiftRule
		if err := tx.Where("id = ? AND company_profile_id = ?", ruleID, companyProfileID).First(&rule).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("rolling shift rule not found")
			}
			return err
		}

		if err := tx.Where("rule_id = ?", rule.ID).Delete(&models.RollingShiftPattern{}).Error; err != nil {
			return err
		}

		if err := tx.Delete(&rule).Error; err != nil {
			return err
		}

		return utils.LogAction(tx, userID, companyProfileID, "Delete rolling shift rule", ipAddress)
	})
}
