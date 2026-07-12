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

type DepartmentServiceInterface interface {
	CreateDepartment(userID, companyProfileID uuid.UUID, req dto.DepartmentRequest, ipAddress string) (*dto.DepartmentPayload, error)
	UpdateDepartment(userID, companyProfileID, departmentID uuid.UUID, req dto.DepartmentRequest, ipAddress string) (*dto.DepartmentPayload, error)
	DeleteDepartment(userID, companyID, departmentID uuid.UUID, ipAddress string) error
	DataDepartment(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataDepartment, error)
}

type DepartmentService struct {
	DB *gorm.DB
}

func NewDepartmentService(db *gorm.DB) DepartmentServiceInterface {
	return &DepartmentService{
		DB: db,
	}
}

type ctxKey string

const txKey ctxKey = "tx"

func (s *DepartmentService) CreateDepartment(userID, companyProfileID uuid.UUID, req dto.DepartmentRequest, ipAddress string) (*dto.DepartmentPayload, error) {

	if req.Name == "" {
		return nil, fmt.Errorf("department name is required")
	}

	var resp *dto.DepartmentPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		// --- CEK DUPLIKASI LANGSUNG DENGAN GORM ---
		var exists bool
		if err := tx.Raw(`
            SELECT EXISTS (
                SELECT 1 FROM departments
                WHERE company_profile_id = ? AND name = ?
            )
        `, companyProfileID, req.Name).Scan(&exists).Error; err != nil {
			return fmt.Errorf("failed checking duplicate department: %w", err)
		}

		if exists {
			return fmt.Errorf("department with name '%s' already exists", req.Name)
		}

		// --- CREATE DEPARTMENT ---
		department := &models.Department{
			ID:               uuid.New(),
			CompanyProfileID: companyProfileID,
			Name:             req.Name,
			CreatedAt:        time.Now(),
		}

		if err := tx.Create(department).Error; err != nil {
			return fmt.Errorf("failed to create department: %w", err)
		}

		// --- AMBIL EMPLOYEE UNTUK LOGGING ---
		var employee models.Employee
		if err := tx.
			Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("cannot log action: employee not found")
		}

		// --- LOG ACTION ---
		if err := utils.LogAction(tx, userID, companyProfileID, "create department", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		// --- RESPONSE ---
		resp = &dto.DepartmentPayload{
			ID:        department.ID.String(),
			Name:      department.Name,
			CreatedAt: helpers.DateFormat(department.CreatedAt),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *DepartmentService) UpdateDepartment(
	userID, companyProfileID, departmentID uuid.UUID,
	req dto.DepartmentRequest,
	ipAddress string,
) (*dto.DepartmentPayload, error) {

	if req.Name == "" {
		return nil, fmt.Errorf("department name is required")
	}

	var resp *dto.DepartmentPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		ctx := context.WithValue(context.Background(), txKey, tx)

		// ============================
		// 1. Ambil department langsung via GORM
		// ============================
		var department models.Department
		if err := tx.WithContext(ctx).
			Where("id = ? AND company_profile_id = ?", departmentID, companyProfileID).
			First(&department).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("department not found")
			}
			return fmt.Errorf("failed to fetch department: %w", err)
		}

		// ============================
		// 2. Cek duplikasi nama (tanpa repo)
		// ============================
		var count int64
		if err := tx.WithContext(ctx).
			Model(&models.Department{}).
			Where("company_profile_id = ? AND name = ? AND id <> ?", companyProfileID, req.Name, department.ID).
			Count(&count).Error; err != nil {

			return fmt.Errorf("failed checking duplicate: %w", err)
		}

		if count > 0 {
			return fmt.Errorf("department with name '%s' already exists", req.Name)
		}

		// ============================
		// 3. Update department
		// ============================
		department.Name = req.Name
		department.UpdatedAt = time.Now()

		if err := tx.WithContext(ctx).Save(&department).Error; err != nil {
			return fmt.Errorf("failed to update department: %w", err)
		}

		// ============================
		// 4. Ambil employee untuk log
		// ============================
		var employee models.Employee
		if err := tx.WithContext(ctx).
			Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).
			First(&employee).Error; err != nil {

			return fmt.Errorf("cannot log action: employee not found")
		}

		// ============================
		// 5. Log action
		// ============================
		if err := utils.LogAction(tx, userID, companyProfileID, "update department", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		// ============================
		// 6. Response
		// ============================
		resp = &dto.DepartmentPayload{
			ID:        department.ID.String(),
			Name:      department.Name,
			CreatedAt: helpers.DateFormat(department.CreatedAt),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *DepartmentService) DeleteDepartment(userID, companyID, departmentID uuid.UUID, ipAddress string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {

		var department models.Department
		if err := tx.
			Where("id = ? AND company_profile_id = ?", departmentID, companyID).
			First(&department).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("department not found")
			}
			return fmt.Errorf("failed to fetch department: %w", err)
		}

		if err := tx.Delete(&department).Error; err != nil {
			return fmt.Errorf("failed to delete department: %w", err)
		}

		var employee models.Employee
		if err := tx.
			Where("user_id = ? AND company_profile_id = ?", userID, companyID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("cannot log action: employee not found")
		}

		// log action
		if err := utils.LogAction(tx, userID, companyID, "delete department", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})
}

func (s *DepartmentService) DataDepartment(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataDepartment, error) {
	var departments []models.Department

	// langsung query ke DB tanpa repository
	if err := s.DB.WithContext(ctx).
		Where("company_profile_id = ?", companyProfileID).
		Order("created_at ASC").
		Find(&departments).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch departments: %w", err)
	}

	// jika kosong
	if len(departments) == 0 {
		return &dto.DataDepartment{
			Count: 0,
			Data:  []dto.DepartmentPayload{},
		}, nil
	}

	// mapping payload
	deptPayloads := make([]dto.DepartmentPayload, 0, len(departments))
	for _, d := range departments {
		deptPayloads = append(deptPayloads, dto.DepartmentPayload{
			ID:        d.ID.String(),
			Name:      d.Name,
			CreatedAt: helpers.DateFormat(d.CreatedAt),
		})
	}

	return &dto.DataDepartment{
		Count: len(departments),
		Data:  deptPayloads,
	}, nil
}
