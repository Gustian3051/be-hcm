package services

import (
	"context"
	"errors"
	"humadify/internal/dto"
	"humadify/internal/models"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PositionServiceInterface interface {
	CreatePosition(ctx context.Context, companyID uuid.UUID, req dto.PositionRequest) (*dto.PositionInfo, error)
	UpdatePosition(ctx context.Context, companyID uuid.UUID, positionID string, req dto.PositionRequest) (*dto.PositionInfo, error)
	DeletePosition(ctx context.Context, companyID uuid.UUID, positionID string) error
	ListPositions(ctx context.Context, companyID uuid.UUID, departmentID *string) (*dto.DataPosition, error)
}

type PositionService struct {
	DB *gorm.DB
}

func NewPositionService(db *gorm.DB) PositionServiceInterface {
	return &PositionService{
		DB: db,
	}
}

func (s *PositionService) CreatePosition(ctx context.Context, companyID uuid.UUID, req dto.PositionRequest) (*dto.PositionInfo, error) {

	deptID, err := uuid.Parse(req.DepartmentID)
	if err != nil {
		return nil, errors.New("invalid departmentId")
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, invalidInput("position name is required")
	}
	if req.Level < 1 || req.Level > 4 {
		return nil, invalidInput("invalid position level")
	}
	if req.IsManagerial && req.Level < 3 {
		return nil, invalidInput("managerial position must have level >= 3")
	}

	var result *dto.PositionInfo

	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		var dept models.Department
		if err := tx.
			Where("id = ? AND company_profile_id = ?", deptID, companyID).
			First(&dept).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("department not found")
			}
			return err
		}

		var count int64
		if err := tx.
			Model(&models.Position{}).
			Where("department_id = ? AND LOWER(name) = LOWER(?)", deptID, req.Name).
			Count(&count).Error; err != nil {
			return err
		}

		if count > 0 {
			return errors.New("duplicate position")
		}

		position := models.Position{
			ID:               uuid.New(),
			CompanyProfileID: companyID,
			DepartmentID:     deptID,
			Name:             req.Name,
			Level:            req.Level,
			IsManagerial:     req.IsManagerial,
		}

		if err := tx.Create(&position).Error; err != nil {
			return err
		}

		result = &dto.PositionInfo{
			ID:           position.ID.String(),
			Department:   dto.DepartmentPayload{ID: dept.ID.String(), Name: dept.Name},
			Name:         position.Name,
			Level:        position.Level,
			IsManagerial: position.IsManagerial,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *PositionService) UpdatePosition(ctx context.Context, companyID uuid.UUID, positionID string, req dto.PositionRequest) (*dto.PositionInfo, error) {

	posID, err := uuid.Parse(positionID)
	if err != nil {
		return nil, errors.New("invalid positionId")
	}

	deptID, err := uuid.Parse(req.DepartmentID)
	if err != nil {
		return nil, errors.New("invalid departmentId")
	}

	if req.Level < 1 || req.Level > 4 {
		return nil, errors.New("invalid position level")
	}

	if req.IsManagerial && req.Level < 3 {
		return nil, errors.New("managerial position must have level >= 3")
	}

	var result *dto.PositionInfo

	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		var position models.Position
		if err := tx.
			Where("id = ? AND company_profile_id = ?", posID, companyID).
			First(&position).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("position not found")
			}
			return err
		}

		var dept models.Department
		if err := tx.
			Where("id = ? AND company_profile_id = ?", deptID, companyID).
			First(&dept).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("department not found")
			}
			return err
		}

		var count int64
		if err := tx.
			Model(&models.Position{}).
			Where(`
				department_id = ?
				AND LOWER(name) = LOWER(?)
				AND id <> ?
			`, deptID, req.Name, posID).
			Count(&count).Error; err != nil {
			return err
		}

		if count > 0 {
			return errors.New("duplicate position")
		}

		var employeeCount int64
		if err := tx.
			Model(&models.Employee{}).
			Where("position_id = ?", posID).
			Count(&employeeCount).Error; err != nil {
			return err
		}

		if employeeCount > 0 && req.Level < position.Level {
			return errors.New("cannot downgrade position level while employees exist")
		}

		position.DepartmentID = deptID
		position.Name = req.Name
		position.Level = req.Level
		position.IsManagerial = req.IsManagerial

		if err := tx.Save(&position).Error; err != nil {
			return err
		}

		result = &dto.PositionInfo{
			ID:           position.ID.String(),
			Department:   dto.DepartmentPayload{ID: dept.ID.String(), Name: dept.Name},
			Name:         position.Name,
			Level:        position.Level,
			IsManagerial: position.IsManagerial,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *PositionService) DeletePosition(ctx context.Context, companyID uuid.UUID, positionID string) error {

	posID, err := uuid.Parse(positionID)
	if err != nil {
		return errors.New("invalid positionId")
	}

	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		var position models.Position
		if err := tx.
			Where("id = ? AND company_profile_id = ?", posID, companyID).
			First(&position).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("position not found")
			}
			return err
		}

		var count int64
		if err := tx.
			Model(&models.Employee{}).
			Where("position_id = ?", posID).
			Count(&count).Error; err != nil {
			return err
		}

		if count > 0 {
			return errors.New("cannot delete position with assigned employees")
		}

		if err := tx.Delete(&position).Error; err != nil {
			return err
		}

		return nil
	})
}

func (s *PositionService) ListPositions(ctx context.Context, companyID uuid.UUID, departmentID *string) (*dto.DataPosition, error) {

	query := s.DB.WithContext(ctx).
		Model(&models.Position{}).
		Where("company_profile_id = ?", companyID)

	if departmentID != nil {
		deptID, err := uuid.Parse(*departmentID)
		if err != nil {
			return nil, errors.New("invalid departmentId")
		}
		query = query.Where("department_id = ?", deptID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	var positions []models.Position
	if err := query.
		Preload("Department").
		Order("level ASC, name ASC").
		Find(&positions).Error; err != nil {
		return nil, err
	}

	data := make([]dto.PositionInfo, 0, len(positions))
	for _, p := range positions {
		data = append(data, dto.PositionInfo{
			ID:           p.ID.String(),
			Department:   dto.DepartmentPayload{ID: p.DepartmentID.String(), Name: p.Department.Name},
			Name:         p.Name,
			Level:        p.Level,
			IsManagerial: p.IsManagerial,
		})
	}

	return &dto.DataPosition{
		Count: int(total),
		Data:  data,
	}, nil
}
