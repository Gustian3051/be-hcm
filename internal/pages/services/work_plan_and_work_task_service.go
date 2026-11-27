package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WorkPlanAndWorkTaskServiceInterface interface {
	CreateWorkPlan(userID, employeeID, companyProfileID uuid.UUID, req dto.WorkPlanRequest, ipAddress string) (*dto.WorkPlanPayload, error)
	DeleteWorkPlan(userID, employeeID, companyProfileID, workPlanID uuid.UUID, ipAddress string) error
	UpdateWorkPlan(userID, employeeID, companyProfileID, workPlanID uuid.UUID, req dto.WorkPlanRequest, ipAddress string) (*dto.WorkPlanPayload, error)

	DataWorkPlan(ctx context.Context, userID, companyProfileID uuid.UUID) (*dto.DataWorkPlan, error)
	DetailWorkPlan(ctx context.Context, userID, companyProfileID, workPlanID uuid.UUID) (*dto.WorkPlanPayload, error)

	// task
	CreateWorkTask(userID, employeeID, companyProfileID, workPlanID uuid.UUID, req dto.WorkTaskRequest, ipAddress string) (*dto.WorkTaskPayload, error)
	UpdateWorkTask(userID, employeID, companyProfileID, workPlanID, taskID uuid.UUID, req dto.WorkTaskRequest, ipAddress string) (*dto.WorkTaskPayload, error)
	DeleteWorkTask(userID, companyProfileID, workPlanID, taskID uuid.UUID, ipAddress string) error
	DataWorkTask(ctx context.Context, userID, companyProfileID, workPlanID uuid.UUID) (*dto.DataWorkTask, error)
	DetailWorkTask(ctx context.Context, userID, companyProfileID, workPlanID, taskID uuid.UUID) (*dto.WorkTaskPayload, error)
}

type WorkPlanAndWorkTaskService struct {
	DB *gorm.DB
}

func NewWorkPlanAndWorkTaskService(db *gorm.DB) WorkPlanAndWorkTaskServiceInterface {
	return &WorkPlanAndWorkTaskService{
		DB: db,
	}
}

func (s *WorkPlanAndWorkTaskService) CreateWorkPlan(userID, employeeID, companyProfileID uuid.UUID, req dto.WorkPlanRequest, ipAddress string) (*dto.WorkPlanPayload, error) {

	var resp *dto.WorkPlanPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee
		if err := tx.
			Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found for user ID %s: %w", userID, err)
		}

		startDate, err := helpers.ParseFlexibleDate(req.StartDate)
		if err != nil {
			return fmt.Errorf("invalid start date: %w", err)
		}
		endDate, err := helpers.ParseFlexibleDate(req.EndDate)
		if err != nil {
			return fmt.Errorf("invalid end date: %w", err)
		}

		if strings.TrimSpace(req.Name) == "" {
			return invalidInput("name is required")
		}
		if startDate != nil && endDate != nil && endDate.Before(*startDate) {
			return invalidInput("endDate must not be before startDate")
		}

		status := req.Status
		if status == "" {
			status = "To Do"
		}

		workPlan := models.WorkPlan{
			ID:               uuid.New(),
			CompanyProfileID: companyProfileID,
			CreatedByID:      employee.ID,
			Name:             req.Name,
			Description:      req.Description,
			StartDate:        startDate,
			EndDate:          endDate,
			Status:           status,
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		}

		if len(req.Department) > 0 {
			var departments []models.Department
			if err := tx.
				Where("id IN ? AND company_profile_id = ?", req.Department, companyProfileID).
				Find(&departments).Error; err != nil {
				return fmt.Errorf("failed to fetch departments: %w", err)
			}

			if len(departments) != distinctCount(req.Department) {
				return invalidInput("one or more departments were not found")
			}

			workPlan.Departments = departments
		}

		if err := tx.Create(&workPlan).Error; err != nil {
			return fmt.Errorf("failed to create work plan: %w", err)
		}

		if err := utils.LogAction(tx, userID, companyProfileID, "created a work plan", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var deptList []dto.DepartmentList
		for _, dep := range workPlan.Departments {
			deptList = append(deptList, dto.DepartmentList{
				ID:   dep.ID.String(),
				Name: dep.Name,
			})
		}

		var startDateStr, endDateStr string
		if workPlan.StartDate != nil {
			startDateStr = helpers.DateFormat(*workPlan.StartDate)
		}
		if workPlan.EndDate != nil {
			endDateStr = helpers.DateFormat(*workPlan.EndDate)
		}

		resp = &dto.WorkPlanPayload{
			ID:          workPlan.ID.String(),
			Name:        workPlan.Name,
			Description: workPlan.Description,
			StartDate:   startDateStr,
			EndDate:     endDateStr,
			Status:      workPlan.Status,
			Department:  deptList,
			CreatedBy:   employee.FullName,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *WorkPlanAndWorkTaskService) UpdateWorkPlan(userID, employeeID, companyProfileID, workPlanID uuid.UUID, req dto.WorkPlanRequest, ipAddress string) (*dto.WorkPlanPayload, error) {

	var resp *dto.WorkPlanPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		var employee models.Employee
		if err := tx.
			Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found for user ID %s: %w", userID, err)
		}

		var workPlan models.WorkPlan
		if err := tx.
			Preload("Departments").
			Where("id = ? AND company_profile_id = ?", workPlanID, companyProfileID).
			First(&workPlan).Error; err != nil {
			return fmt.Errorf("work plan not found for ID %s: %w", workPlanID, err)
		}

		allowed := workPlan.CreatedByID == employee.ID

		if !allowed && len(workPlan.Departments) > 0 && employee.DepartmentID != nil {
			for _, d := range workPlan.Departments {
				if d.ID == *employee.DepartmentID {
					allowed = true
					break
				}
			}
		}

		if !allowed {
			return fmt.Errorf("you are not allowed to update this work plan")
		}

		if req.StartDate != "" {
			startDate, err := helpers.ParseFlexibleDate(req.StartDate)
			if err != nil {
				return fmt.Errorf("invalid start date: %w", err)
			}
			workPlan.StartDate = startDate
		}

		if req.EndDate != "" {
			endDate, err := helpers.ParseFlexibleDate(req.EndDate)
			if err != nil {
				return fmt.Errorf("invalid end date: %w", err)
			}
			workPlan.EndDate = endDate
		}

		if workPlan.StartDate != nil && workPlan.EndDate != nil && workPlan.EndDate.Before(*workPlan.StartDate) {
			return invalidInput("endDate must not be before startDate")
		}

		if req.Name != "" {
			workPlan.Name = req.Name
		}

		if req.Description != "" {
			workPlan.Description = req.Description
		}

		if req.Status != "" {
			workPlan.Status = req.Status
		}

		if req.Department != nil {

			if len(req.Department) == 0 {
				if err := tx.Model(&workPlan).Association("Departments").Clear(); err != nil {
					return fmt.Errorf("failed to clear department associations: %w", err)
				}
			} else {

				var departments []models.Department
				if err := tx.
					Where("id IN ? AND company_profile_id = ?", req.Department, companyProfileID).
					Find(&departments).Error; err != nil {
					return fmt.Errorf("failed to fetch departments: %w", err)
				}

				if len(departments) != distinctCount(req.Department) {
					return invalidInput("one or more departments were not found")
				}

				if err := tx.Model(&workPlan).Association("Departments").Replace(departments); err != nil {
					return fmt.Errorf("failed to update department associations: %w", err)
				}
			}
		}

		workPlan.UpdatedAt = time.Now()
		if err := tx.Save(&workPlan).Error; err != nil {
			return fmt.Errorf("failed to update work plan: %w", err)
		}

		if err := tx.
			Preload("Departments").
			First(&workPlan, "id = ?", workPlanID).Error; err != nil {
			return fmt.Errorf("failed to reload updated work plan: %w", err)
		}

		if err := utils.LogAction(tx, userID, companyProfileID,
			fmt.Sprintf("updated work plan %s", workPlan.Name),
			ipAddress,
		); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var deptList []dto.DepartmentList
		for _, dep := range workPlan.Departments {
			deptList = append(deptList, dto.DepartmentList{
				ID:   dep.ID.String(),
				Name: dep.Name,
			})
		}

		var startDateStr, endDateStr string
		if workPlan.StartDate != nil {
			startDateStr = helpers.DateFormat(*workPlan.StartDate)
		}
		if workPlan.EndDate != nil {
			endDateStr = helpers.DateFormat(*workPlan.EndDate)
		}

		resp = &dto.WorkPlanPayload{
			ID:          workPlan.ID.String(),
			Name:        workPlan.Name,
			Description: workPlan.Description,
			StartDate:   startDateStr,
			EndDate:     endDateStr,
			Status:      workPlan.Status,
			Department:  deptList,
			CreatedBy:   employee.FullName,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *WorkPlanAndWorkTaskService) DeleteWorkPlan(userID, employeeID, companyProfileID, workPlanID uuid.UUID, ipAddress string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee
		if err := tx.
			Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found for user ID %s", userID)
		}

		var workPlan models.WorkPlan
		if err := tx.
			Preload("Departments").
			Where("id = ? AND company_profile_id = ?", workPlanID, companyProfileID).
			First(&workPlan).Error; err != nil {
			return fmt.Errorf("work plan not found for ID %s", workPlanID)
		}

		allowed := workPlan.CreatedByID == employee.ID
		if !allowed && len(workPlan.Departments) > 0 && employee.DepartmentID != nil {
			for _, d := range workPlan.Departments {
				if d.ID == *employee.DepartmentID {
					allowed = true
					break
				}
			}
		}
		if !allowed {
			return fmt.Errorf("you are not allowed to delete this work plan")
		}

		if err := tx.Model(&workPlan).Association("Departments").Clear(); err != nil {
			return fmt.Errorf("failed to clear department relations: %w", err)
		}

		if err := tx.Delete(&workPlan).Error; err != nil {
			return fmt.Errorf("failed to delete work plan: %w", err)
		}

		if err := utils.LogAction(tx, userID, companyProfileID, fmt.Sprintf("deleted work plan %s", workPlan.Name), ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})
}

func (s *WorkPlanAndWorkTaskService) DataWorkPlan(ctx context.Context, userID, companyProfileID uuid.UUID) (*dto.DataWorkPlan, error) {
	var result dto.DataWorkPlan

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee
		if err := tx.
			Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found for user ID %s", userID)
		}

		var workPlans []models.WorkPlan
		if err := tx.
			Preload("CreatedBy").
			Preload("Departments").
			Where("company_profile_id = ?", companyProfileID).
			Find(&workPlans).Error; err != nil {
			return fmt.Errorf("failed to fetch work plans: %w", err)
		}

		var payloads []dto.WorkPlanPayload
		for _, wp := range workPlans {
			// Tentukan apakah work plan ini boleh dilihat oleh employee
			isVisible := wp.CreatedByID == employee.ID
			if !isVisible && len(wp.Departments) > 0 && employee.DepartmentID != nil {
				for _, d := range wp.Departments {
					if d.ID == *employee.DepartmentID {
						isVisible = true
						break
					}
				}
			}
			if !isVisible {
				continue
			}

			var deptList []dto.DepartmentList
			for _, dep := range wp.Departments {
				deptList = append(deptList, dto.DepartmentList{
					ID:   dep.ID.String(),
					Name: dep.Name,
				})
			}

			var startDateStr, endDateStr string
			if wp.StartDate != nil {
				startDateStr = helpers.DateFormat(*wp.StartDate)
			}
			if wp.EndDate != nil {
				endDateStr = helpers.DateFormat(*wp.EndDate)
			}

			payloads = append(payloads, dto.WorkPlanPayload{
				ID:          wp.ID.String(),
				Name:        wp.Name,
				Description: wp.Description,
				StartDate:   startDateStr,
				EndDate:     endDateStr,
				Status:      wp.Status,
				Department:  deptList,
				CreatedBy:   wp.CreatedBy.FullName,
			})
		}

		result = dto.DataWorkPlan{
			Count: len(payloads),
			Data:  payloads,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (s *WorkPlanAndWorkTaskService) DetailWorkPlan(ctx context.Context, userID, companyProfileID, workPlanID uuid.UUID) (*dto.WorkPlanPayload, error) {
	var response *dto.WorkPlanPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee
		if err := tx.
			Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found for user ID %s", userID)
		}

		var wp models.WorkPlan
		if err := tx.
			Preload("CreatedBy").
			Preload("Departments").
			Where("id = ? AND company_profile_id = ?", workPlanID, companyProfileID).
			First(&wp).Error; err != nil {
			return fmt.Errorf("work plan not found: %w", err)
		}

		isVisible := wp.CreatedByID == employee.ID
		if !isVisible && len(wp.Departments) > 0 && employee.DepartmentID != nil {
			for _, d := range wp.Departments {
				if d.ID == *employee.DepartmentID {
					isVisible = true
					break
				}
			}
		}

		if !isVisible {
			return fmt.Errorf("unauthorized: employee not allowed to view this work plan")
		}

		var deptList []dto.DepartmentList
		for _, dep := range wp.Departments {
			deptList = append(deptList, dto.DepartmentList{
				ID:   dep.ID.String(),
				Name: dep.Name,
			})
		}

		var startDateStr, endDateStr string
		if wp.StartDate != nil {
			startDateStr = helpers.DateFormat(*wp.StartDate)
		}
		if wp.EndDate != nil {
			endDateStr = helpers.DateFormat(*wp.EndDate)
		}

		payload := dto.WorkPlanPayload{
			ID:          wp.ID.String(),
			Name:        wp.Name,
			Description: wp.Description,
			StartDate:   startDateStr,
			EndDate:     endDateStr,
			Status:      wp.Status,
			Department:  deptList,
			CreatedBy:   wp.CreatedBy.FullName,
		}

		response = &payload
		return nil
	})

	if err != nil {
		return nil, err
	}

	return response, nil
}

// ====================Task====================

func (s *WorkPlanAndWorkTaskService) CreateWorkTask(
	userID, employeeID, companyProfileID, workPlanID uuid.UUID,
	req dto.WorkTaskRequest,
	ipAddress string,
) (*dto.WorkTaskPayload, error) {

	var resp *dto.WorkTaskPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		// ============================
		// 1. FIND EMPLOYEE
		// ============================
		var employee models.Employee
		if err := tx.
			Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found for user ID %s: %w", userID, err)
		}

		// ============================
		// 2. FIND WORK PLAN
		// ============================
		var workPlan models.WorkPlan
		if err := tx.
			Preload("Departments").
			Where("id = ? AND company_profile_id = ?", workPlanID, companyProfileID).
			First(&workPlan).Error; err != nil {
			return fmt.Errorf("work plan not found for ID %s: %w", workPlanID, err)
		}

		// ============================
		if !canAccessPlan(&employee, &workPlan) {
			return ErrPlanAccessDenied
		}

		// 3. PARSE DATES
		// ============================
		var startDatePtr, endDatePtr *time.Time
		if req.StartDate != "" {
			startDate, err := helpers.ParseFlexibleDate(req.StartDate)
			if err != nil {
				return fmt.Errorf("invalid start date: %w", err)
			}
			startDatePtr = startDate
		}
		if req.EndDate != "" {
			endDate, err := helpers.ParseFlexibleDate(req.EndDate)
			if err != nil {
				return fmt.Errorf("invalid end date: %w", err)
			}
			endDatePtr = endDate
		}

		status := req.Status
		if status == "" {
			status = "to do"
		}

		// ============================
		// 4. CREATE WORK TASK
		// ============================
		workTask := models.WorkTask{
			ID:               uuid.New(),
			CompanyProfileID: companyProfileID,
			WorkPlanID:       workPlanID,
			CreatedByID:      employee.ID,
			Name:             req.Name,
			Status:           status,
			Priority:         req.Priority,
			StartDate:        startDatePtr,
			EndDate:          endDatePtr,
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		}

		if err := tx.Create(&workTask).Error; err != nil {
			return fmt.Errorf("failed to create work task: %w", err)
		}

		// ============================
		// 5. ASSIGN EMPLOYEES
		// ============================
		var assignedResp []dto.AssignedEmployees
		if len(req.AssignedTo) > 0 {
			var assignedEmployees []models.Employee
			for _, empStr := range req.AssignedTo {
				empID, err := uuid.Parse(empStr)
				if err != nil {
					return fmt.Errorf("invalid assignedTo ID format: %s", empStr)
				}

				var assigned models.Employee
				if err := tx.
					Preload("User").
					Where("id = ? AND company_profile_id = ?", empID, companyProfileID).
					First(&assigned).Error; err != nil {
					return fmt.Errorf("assigned employee not found: %s", empID)
				}
				assignedEmployees = append(assignedEmployees, assigned)

				assignedResp = append(assignedResp, dto.AssignedEmployees{
					ID:       assigned.ID.String(),
					FullName: assigned.FullName,
				})
			}

			if err := tx.Model(&workTask).Association("AssignedEmployees").Replace(assignedEmployees); err != nil {
				return fmt.Errorf("failed to assign employees: %w", err)
			}
		}

		// ============================
		// 6. LOG ACTION
		// ============================
		if err := utils.LogAction(tx, userID, companyProfileID, "created a work task", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		// ============================
		// 7. BUILD RESPONSE
		// ============================
		var startDateStr, endDateStr string
		if workTask.StartDate != nil {
			startDateStr = helpers.DateFormat(*workTask.StartDate)
		}
		if workTask.EndDate != nil {
			endDateStr = helpers.DateFormat(*workTask.EndDate)
		}

		resp = &dto.WorkTaskPayload{
			ID:         workTask.ID.String(),
			WorkPlanID: workPlan.ID.String(),
			Name:       workTask.Name,
			Status:     workTask.Status,
			Priority:   workTask.Priority,
			StartDate:  startDateStr,
			EndDate:    endDateStr,
			AssignedTo: assignedResp,
			CreatedBy:  employee.FullName,
			CreatedAt:  helpers.DateFormat(workTask.CreatedAt),
			UpdatedAt:  helpers.DateFormat(workTask.UpdatedAt),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *WorkPlanAndWorkTaskService) UpdateWorkTask(userID, employeeID, companyProfileID, workPlanID, taskID uuid.UUID, req dto.WorkTaskRequest, ipAddress string) (*dto.WorkTaskPayload, error) {

	var resp *dto.WorkTaskPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		// ============================
		// 1. FIND EMPLOYEE
		// ============================
		var employee models.Employee
		if err := tx.
			Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found: %w", err)
		}

		// ============================
		// 2. FIND WORK TASK
		// ============================
		var task models.WorkTask
		if err := tx.
			Preload("AssignedEmployees.User").
			Where("id = ? AND work_plan_id = ? AND company_profile_id = ?", taskID, workPlanID, companyProfileID).
			First(&task).Error; err != nil {
			return fmt.Errorf("task not found for ID %s: %w", taskID, err)
		}

		// ============================
		// 3. CHECK PERMISSION
		// ============================
		if task.CreatedByID != employee.ID {
			return fmt.Errorf("you are not authorized to update this task")
		}

		// ============================
		// 4. PARSE DATES
		// ============================
		if req.StartDate != "" {
			startDate, err := helpers.ParseFlexibleDate(req.StartDate)
			if err != nil {
				return fmt.Errorf("invalid start date: %w", err)
			}
			task.StartDate = startDate
		}
		if req.EndDate != "" {
			endDate, err := helpers.ParseFlexibleDate(req.EndDate)
			if err != nil {
				return fmt.Errorf("invalid end date: %w", err)
			}
			task.EndDate = endDate
		}

		// ============================
		// 5. UPDATE FIELDS
		// ============================
		if req.Name != "" {
			task.Name = req.Name
		}
		if req.Status != "" {
			task.Status = req.Status
		}
		if req.Priority != "" {
			task.Priority = req.Priority
		}

		// ============================
		// 6. UPDATE ASSIGNED EMPLOYEES
		// ============================
		var assignedResp []dto.AssignedEmployees
		if req.AssignedTo != nil {
			var assignedEmployees []models.Employee
			for _, empStr := range req.AssignedTo {
				empID, err := uuid.Parse(empStr)
				if err != nil {
					return fmt.Errorf("invalid assignedTo ID format: %s", empStr)
				}

				var assigned models.Employee
				if err := tx.
					Preload("User").
					Where("id = ? AND company_profile_id = ?", empID, companyProfileID).
					First(&assigned).Error; err != nil {
					return fmt.Errorf("assigned employee not found: %s", empID)
				}
				assignedEmployees = append(assignedEmployees, assigned)

				assignedResp = append(assignedResp, dto.AssignedEmployees{
					ID:       assigned.ID.String(),
					FullName: assigned.FullName,
				})
			}

			association := tx.Model(&task).Association("AssignedEmployees")
			var err error
			if len(assignedEmployees) == 0 {
				err = association.Clear()
			} else {
				err = association.Replace(assignedEmployees)
			}
			if err != nil {
				return fmt.Errorf("failed to update assigned employees: %w", err)
			}
		} else {
			for _, a := range task.AssignedEmployees {
				assignedResp = append(assignedResp, dto.AssignedEmployees{ID: a.ID.String(), FullName: a.FullName})
			}
		}

		// ============================
		// 7. UPDATE TIMESTAMPS
		// ============================
		task.UpdatedAt = time.Now()
		if err := tx.Omit(clause.Associations).Save(&task).Error; err != nil {
			return fmt.Errorf("failed to update task: %w", err)
		}

		if err := utils.LogAction(tx, userID, companyProfileID,
			fmt.Sprintf("updated work task %s", task.Name), ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		// ============================
		// 8. BUILD RESPONSE
		// ============================
		var startDateStr, endDateStr string
		if task.StartDate != nil {
			startDateStr = helpers.DateFormat(*task.StartDate)
		}
		if task.EndDate != nil {
			endDateStr = helpers.DateFormat(*task.EndDate)
		}

		resp = &dto.WorkTaskPayload{
			ID:         task.ID.String(),
			WorkPlanID: task.WorkPlanID.String(),
			Name:       task.Name,
			Status:     task.Status,
			Priority:   task.Priority,
			StartDate:  startDateStr,
			EndDate:    endDateStr,
			AssignedTo: assignedResp,
			CreatedBy:  employee.FullName,
			CreatedAt:  helpers.DateFormat(task.CreatedAt),
			UpdatedAt:  helpers.DateFormat(task.UpdatedAt),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *WorkPlanAndWorkTaskService) DeleteWorkTask(userID, companyProfileID, workPlanID, taskID uuid.UUID, ipAddress string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		employee, plan, err := planForActor(tx, userID, companyProfileID, workPlanID)
		if err != nil {
			return err
		}

		var workTask models.WorkTask

		if err := tx.
			Where("id = ? AND work_plan_id = ? AND company_profile_id = ?", taskID, workPlanID, companyProfileID).
			First(&workTask).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("work task not found")
			}
			return err
		}

		// Only the creator of the task or of the plan may delete it.
		if workTask.CreatedByID != employee.ID && plan.CreatedByID != employee.ID {
			return ErrPlanAccessDenied
		}

		if err := tx.Delete(&workTask).Error; err != nil {
			return fmt.Errorf("failed to delete work task: %w", err)
		}

		if err := utils.LogAction(tx, userID, companyProfileID, "deleted a work task", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})
}

func (s *WorkPlanAndWorkTaskService) DataWorkTask(ctx context.Context, userID, companyProfileID, workPlanID uuid.UUID) (*dto.DataWorkTask, error) {
	if _, _, err := planForActor(s.DB, userID, companyProfileID, workPlanID); err != nil {
		return nil, err
	}

	var tasks []models.WorkTask

	err := s.DB.
		Preload("AssignedEmployees.User").
		Preload("CreatedBy").
		Where("company_profile_id = ? AND work_plan_id = ?", companyProfileID, workPlanID).
		Order("created_at DESC").
		Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch work tasks: %w", err)
	}

	var payloads []dto.WorkTaskPayload

	for _, task := range tasks {
		var assignedList []dto.AssignedEmployees
		for _, a := range task.AssignedEmployees {
			assignedList = append(assignedList, dto.AssignedEmployees{
				ID:       a.ID.String(),
				FullName: a.FullName,
			})
		}

		var startDateStr, endDateStr string
		if task.StartDate != nil {
			startDateStr = helpers.DateFormat(*task.StartDate)
		}
		if task.EndDate != nil {
			endDateStr = helpers.DateFormat(*task.EndDate)
		}

		payload := dto.WorkTaskPayload{
			ID:         task.ID.String(),
			WorkPlanID: task.WorkPlanID.String(),
			Name:       task.Name,
			Status:     task.Status,
			Priority:   task.Priority,
			StartDate:  startDateStr,
			EndDate:    endDateStr,
			AssignedTo: assignedList,
			CreatedBy:  task.CreatedBy.FullName,
			CreatedAt:  helpers.DateFormat(task.CreatedAt),
			UpdatedAt:  helpers.DateFormat(task.UpdatedAt),
		}

		payloads = append(payloads, payload)
	}

	response := &dto.DataWorkTask{
		Count: len(payloads),
		Data:  payloads,
	}

	return response, nil
}

func (s *WorkPlanAndWorkTaskService) DetailWorkTask(ctx context.Context, userID, companyProfileID, workPlanID, taskID uuid.UUID) (*dto.WorkTaskPayload, error) {
	if _, _, err := planForActor(s.DB, userID, companyProfileID, workPlanID); err != nil {
		return nil, err
	}

	var task models.WorkTask

	err := s.DB.
		Preload("AssignedEmployees.User").
		Preload("CreatedBy").
		Where("id = ? AND work_plan_id = ? AND company_profile_id = ?", taskID, workPlanID, companyProfileID).
		First(&task).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("work task not found")
		}
		return nil, fmt.Errorf("failed to fetch work task: %w", err)
	}

	var assignedList []dto.AssignedEmployees
	for _, a := range task.AssignedEmployees {
		assignedList = append(assignedList, dto.AssignedEmployees{
			ID:       a.ID.String(),
			FullName: a.FullName,
		})
	}

	var startDateStr, endDateStr string
	if task.StartDate != nil {
		startDateStr = helpers.DateFormat(*task.StartDate)
	}
	if task.EndDate != nil {
		endDateStr = helpers.DateFormat(*task.EndDate)
	}

	response := &dto.WorkTaskPayload{
		ID:         task.ID.String(),
		Name:       task.Name,
		Status:     task.Status,
		Priority:   task.Priority,
		StartDate:  startDateStr,
		EndDate:    endDateStr,
		WorkPlanID: task.WorkPlanID.String(),
		AssignedTo: assignedList,
		CreatedBy:  task.CreatedBy.FullName,
		CreatedAt:  helpers.DateFormat(task.CreatedAt),
		UpdatedAt:  helpers.DateFormat(task.UpdatedAt),
	}

	return response, nil
}

// canAccessPlan is the visibility rule of plans: the creator, or a member of one
// of the plan's departments.
func canAccessPlan(employee *models.Employee, plan *models.WorkPlan) bool {
	if plan.CreatedByID == employee.ID {
		return true
	}
	if employee.DepartmentID == nil {
		return false
	}
	for _, department := range plan.Departments {
		if department.ID == *employee.DepartmentID {
			return true
		}
	}
	return false
}

// planForActor loads the plan and requires that the user may access it.
func planForActor(db *gorm.DB, userID, companyID, planID uuid.UUID) (*models.Employee, *models.WorkPlan, error) {
	var employee models.Employee
	if err := db.Where("user_id = ? AND company_profile_id = ?", userID, companyID).First(&employee).Error; err != nil {
		return nil, nil, fmt.Errorf("employee not found: %w", err)
	}
	var plan models.WorkPlan
	if err := db.Preload("Departments").Where("id = ? AND company_profile_id = ?", planID, companyID).First(&plan).Error; err != nil {
		return nil, nil, fmt.Errorf("work plan not found: %w", err)
	}
	if !canAccessPlan(&employee, &plan) {
		return nil, nil, ErrPlanAccessDenied
	}
	return &employee, &plan, nil
}

func distinctCount(values []string) int {
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		seen[strings.ToLower(strings.TrimSpace(value))] = true
	}
	return len(seen)
}
