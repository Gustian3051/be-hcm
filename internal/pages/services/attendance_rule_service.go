package services

import (
	"errors"
	"fmt"
	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AttendanceRuleServiceInterface interface {
	CreateAttendanceRule(userID, companyProfileID uuid.UUID, ipAddress string, req dto.AttendanceRuleRequest) (*dto.AttendanceRuleInfo, error)
	GetAttendanceRule(companyProfileID uuid.UUID) (*dto.AttendanceRuleInfo, error)
	DeleteAttendanceRule(userID, attencaneRuleID, companyProfileID uuid.UUID, ipAddress string) error
	UpdateAttendanceRule(userID, attencaneRuleID, companyProfileID uuid.UUID, ipAddress string, req dto.AttendanceRuleRequest) (*dto.AttendanceRuleInfo, error)
}

type AttendanceRuleService struct {
	DB *gorm.DB
}

func NewAttendanceRuleService(db *gorm.DB) AttendanceRuleServiceInterface {
	return &AttendanceRuleService{
		DB: db,
	}
}

// Attendance Rule
func (s *AttendanceRuleService) GetAttendanceRule(companyProfileID uuid.UUID) (*dto.AttendanceRuleInfo, error) {
	var rule models.AttendanceRule

	err := s.DB.
		Where("company_profile_id = ?", companyProfileID).
		First(&rule).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil // company belum punya rule
	}
	if err != nil {
		return nil, fmt.Errorf("failed to fetch attendance rule: %w", err)
	}

	return &dto.AttendanceRuleInfo{
		ID:              rule.ID.String(),
		OfficeLatitude:  rule.OfficeLatitude,
		OfficeLongitude: rule.OfficeLongitude,
		RadiusMeters:    rule.RadiusMeters,
		MaxLateMinutes:  rule.MaxLateMinutes,
		MaxLateCheckIn:  rule.MaxLateCheckIn,
		MaxLateCheckOut: rule.MaxLateCheckOut,
		CreatedAt:       helpers.DateFormat(rule.CreatedAt),
		UpdatedAt:       helpers.DateFormat(rule.UpdatedAt),
	}, nil
}

func (s *AttendanceRuleService) CreateAttendanceRule(userID, companyProfileID uuid.UUID, ipAddress string, req dto.AttendanceRuleRequest) (*dto.AttendanceRuleInfo, error) {

	// cek apakah sudah ada attendance rule
	var existing models.AttendanceRule
	if err := s.DB.
		Where("company_profile_id = ?", companyProfileID).
		First(&existing).Error; err == nil {
		return nil, fmt.Errorf("attendance rule already exists for this company")
	}

	now := time.Now()
	var result dto.AttendanceRuleInfo

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		rule := models.AttendanceRule{
			ID:               uuid.New(),
			CompanyProfileID: companyProfileID,
			OfficeLatitude:   req.OfficeLatitude,
			OfficeLongitude:  req.OfficeLongitude,
			RadiusMeters:     intValue(req.RadiusMeters),
			MaxLateMinutes:   intValue(req.MaxLateMinutes),
			MaxLateCheckIn:   intValue(req.MaxLateCheckIn),
			MaxLateCheckOut:  intValue(req.MaxLateCheckOut),
			CreatedAt:        now,
			UpdatedAt:        now,
		}

		if err := tx.Create(&rule).Error; err != nil {
			return fmt.Errorf("failed to create attendance rule: %w", err)
		}

		if err := utils.LogAction(
			tx, userID, companyProfileID, "Membuat aturan absen", ipAddress,
		); err != nil {
			return err
		}

		result = dto.AttendanceRuleInfo{
			ID:              rule.ID.String(),
			OfficeLatitude:  rule.OfficeLatitude,
			OfficeLongitude: rule.OfficeLongitude,
			RadiusMeters:    rule.RadiusMeters,
			MaxLateMinutes:  rule.MaxLateMinutes,
			MaxLateCheckIn:  rule.MaxLateCheckIn,
			MaxLateCheckOut: rule.MaxLateCheckOut,
			CreatedAt:       helpers.DateFormat(rule.CreatedAt),
			UpdatedAt:       helpers.DateFormat(rule.UpdatedAt),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (s *AttendanceRuleService) UpdateAttendanceRule(userID, attendanceRuleID, companyProfileID uuid.UUID, ipAddress string, req dto.AttendanceRuleRequest) (*dto.AttendanceRuleInfo, error) {

	var rule models.AttendanceRule

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ? AND company_profile_id = ?", attendanceRuleID, companyProfileID).
			First(&rule).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("attendance rule does not exist")
			}
			return err
		}

		updates := map[string]interface{}{
			"office_latitude":    req.OfficeLatitude,
			"office_longitude":   req.OfficeLongitude,
			"radius_meters":      intValue(req.RadiusMeters),
			"max_late_minutes":   intValue(req.MaxLateMinutes),
			"max_late_check_in":  intValue(req.MaxLateCheckIn),
			"max_late_check_out": intValue(req.MaxLateCheckOut),
			"updated_at":         time.Now(),
		}

		if err := tx.Model(&rule).Updates(updates).Error; err != nil {
			return err
		}

		return utils.LogAction(
			tx, userID, companyProfileID, "Memperbarui aturan absen", ipAddress,
		)
	})

	if err != nil {
		return nil, err
	}

	return &dto.AttendanceRuleInfo{
		ID:              rule.ID.String(),
		OfficeLatitude:  rule.OfficeLatitude,
		OfficeLongitude: rule.OfficeLongitude,
		RadiusMeters:    rule.RadiusMeters,
		MaxLateMinutes:  rule.MaxLateMinutes,
		MaxLateCheckIn:  rule.MaxLateCheckIn,
		MaxLateCheckOut: rule.MaxLateCheckOut,
		CreatedAt:       helpers.DateFormat(rule.CreatedAt),
		UpdatedAt:       helpers.DateFormat(rule.UpdatedAt),
	}, nil
}

func (s *AttendanceRuleService) DeleteAttendanceRule(userID, attendanceRuleID, companyProfileID uuid.UUID, ipAddress string) error {

	return s.DB.Transaction(func(tx *gorm.DB) error {
		var rule models.AttendanceRule

		if err := tx.Where("id = ? AND company_profile_id = ?", attendanceRuleID, companyProfileID).
			First(&rule).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("attendance rule does not exist")
			}
			return err
		}

		if err := tx.Delete(&rule).Error; err != nil {
			return err
		}

		return utils.LogAction(
			tx, userID, companyProfileID, "Hapus aturan absen", ipAddress,
		)
	})
}

func intValue(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}
