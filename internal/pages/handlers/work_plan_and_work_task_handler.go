package handlers

import (
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type WorkPlanAndWorkTaskHandler struct {
	WorkPlanAndWorkTaskService services.WorkPlanAndWorkTaskServiceInterface
}

func NewWorkPlanAndWorkTaskHandler(workPlanAndWorkTaskService services.WorkPlanAndWorkTaskServiceInterface) *WorkPlanAndWorkTaskHandler {
	return &WorkPlanAndWorkTaskHandler{
		WorkPlanAndWorkTaskService: workPlanAndWorkTaskService,
	}
}

// CreateWorkPlanHandler godoc
// @ID CreateWorkPlanHandler
// @Security BearerToken
// @Summary Create a new work plan
// @Description Create a new work plan for the authenticated company and user
// @Tags Work-Plan-And-Work-Task
// @Accept json
// @Produce json
// @Param request body dto.WorkPlanRequest true "Work plan payload"
// @Success 201 {object} dto.WorkPlanPayload "Work plan created successfully"
// @Failure 400 {object} dto.Error "Invalid user, company ID or request payload"
// @Failure 500 {object} dto.Error "Failed to create work plan"
// @Router /api/work-plan/create [post]
func (h *WorkPlanAndWorkTaskHandler) CreateWorkPlanHandler(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	employeeIDStr := middleware.GetEmployeeID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateWorkPlanHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}
	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateWorkPlanHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  publicDetail(err),
		})
		return
	}
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateWorkPlanHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  publicDetail(err),
		})
		return
	}

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	var req dto.WorkPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] CreateWorkPlanHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.WorkPlanAndWorkTaskService.CreateWorkPlan(userID, employeeID, companyID, req, ipAddress)
	if err != nil {
		if respondKnownError(c, err) {
			return
		}
		log.Printf("[ERROR] CreateWorkPlanHandler: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to create work plan",
			Detail:  publicDetail(err)})
		return
	}

	log.Printf("[INFO] CreateWorkPlanHandler - work plan created successfully")
	c.JSON(http.StatusCreated, resp)
}

// UpdateWorkPlanHandler godoc
// @ID UpdateWorkPlanHandler
// @Summary Update an existing work plan
// @Description Update a specific work plan by its ID for the authenticated company
// @Tags Work-Plan-And-Work-Task
// @Security BearerToken
// @Accept json
// @Produce json
// @Param work_plan_id path string true "Work Plan ID"
// @Param request body dto.WorkPlanRequest true "Updated work plan payload"
// @Success 200 {object} dto.WorkPlanPayload "Work plan updated successfully"
// @Failure 400 {object} dto.Error "Invalid user, company, or work plan ID / invalid request body"
// @Failure 500 {object} dto.Error "Failed to update work plan"
// @Router /api/work-plan/update/{work_plan_id} [put]
func (h *WorkPlanAndWorkTaskHandler) UpdateWorkPlanHandler(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	workPlanIDStr := c.Param("work_plan_id")

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateWorkPlanHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateWorkPlanHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  publicDetail(err),
		})
		return
	}

	workPlanID, err := uuid.Parse(workPlanIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateWorkPlanHandler - invalid work plan ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid work plan ID",
			Detail:  publicDetail(err),
		})
		return
	}

	var req dto.WorkPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] UpdateWorkPlanHandler - bind JSON error: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request body",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.WorkPlanAndWorkTaskService.UpdateWorkPlan(userID, uuid.Nil, companyProfileID, workPlanID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] UpdateWorkPlanHandler - update failed: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to update work plan",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] UpdateWorkPlanHandler - work plan updated successfully")
	c.JSON(http.StatusOK, resp)
}

// DeleteWorkPlanHandler godoc
// @ID DeleteWorkPlanHandler
// @Security BearerToken
// @Summary Delete a work plan
// @Description Delete a specific work plan by its ID for the authenticated company
// @Tags Work-Plan-And-Work-Task
// @Produce json
// @Param work_plan_id path string true "Work Plan ID"
// @Success 200 {object} dto.Success "Work plan deleted successfully"
// @Failure 400 {object} dto.Error "Invalid user, company, or work plan ID"
// @Failure 500 {object} dto.Error "Failed to delete work plan"
// @Router /api/work-plan/delete/{work_plan_id} [delete]
func (h *WorkPlanAndWorkTaskHandler) DeleteWorkPlanHandler(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	workPlanIDStr := c.Param("work_plan_id")

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteWorkPlanHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteWorkPlanHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  publicDetail(err),
		})
		return
	}

	workPlanID, err := uuid.Parse(workPlanIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteWorkPlanHandler - invalid work plan ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid work plan ID",
			Detail:  publicDetail(err),
		})
		return
	}

	if err := h.WorkPlanAndWorkTaskService.DeleteWorkPlan(userID, uuid.Nil, companyProfileID, workPlanID, ipAddress); err != nil {
		if respondKnownError(c, err) {
			return
		}
		log.Printf("[ERROR] DeleteWorkPlanHandler - delete failed: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to delete work plan",
			Detail:  publicDetail(err),
		})
		return
	}

	c.JSON(http.StatusOK, dto.Success{
		Message: "work plan deleted successfully",
	})
}

// DataWorkPlanHandler godoc
// @ID DataWorkPlanHandler
// @Security BearerToken
// @Summary Get all work plans
// @Description Retrieve all work plans for the authenticated user and company
// @Tags Work-Plan-And-Work-Task
// @Produce json
// @Success 200 {object} dto.DataWorkPlan "Work plans retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid user or company ID"
// @Failure 500 {object} dto.Error "Failed to fetch work plans"
// @Router /api/work-plan/data [get]
func (h *WorkPlanAndWorkTaskHandler) DataWorkPlanHandler(c *gin.Context) {
	ctx := c.Request.Context()
	userIDStr := middleware.GetUserID(c)
	companyProfileIDStr := middleware.GetCompanyProfileID(c)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] GetAllWorkPlansHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] GetAllWorkPlansHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.WorkPlanAndWorkTaskService.DataWorkPlan(ctx, userID, companyProfileID)
	if err != nil {
		log.Printf("[ERROR] GetAllWorkPlansHandler - fetch failed: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch work plans",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] GetAllWorkPlansHandler - work plans fetched successfully, userID: %s, companyProfileID: %s", userIDStr, companyProfileIDStr)
	c.JSON(http.StatusOK, dto.DataWorkPlan{
		Count: resp.Count,
		Data:  resp.Data,
	})
}

// DetailWorkPlanHandler godoc
// @ID DetailWorkPlanHandler
// @Security BearerToken
// @Summary Get work plan by ID
// @Description Retrieve a specific work plan by its ID for the authenticated user and company
// @Tags Work-Plan-And-Work-Task
// @Produce json
// @Param work_plan_id path string true "Work Plan ID"
// @Success 200 {object} dto.WorkPlanPayload "Work plan retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid user, company, or work plan ID"
// @Failure 500 {object} dto.Error "Failed to fetch work plan"
// @Router /api/work-plan/detail/{work_plan_id} [get]
func (h *WorkPlanAndWorkTaskHandler) DetailWorkPlanHandler(c *gin.Context) {
	workPlanIDStr := c.Param("work_plan_id")

	ctx := c.Request.Context()
	userIDStr := middleware.GetUserID(c)
	companyProfileIDStr := middleware.GetCompanyProfileID(c)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] GetWorkPlanByIDHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] GetWorkPlanByIDHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  publicDetail(err),
		})
		return
	}

	workPlanID, err := uuid.Parse(workPlanIDStr)
	if err != nil {
		log.Printf("[ERROR] GetWorkPlanByIDHandler - invalid work plan ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid work plan ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.WorkPlanAndWorkTaskService.DetailWorkPlan(ctx, userID, companyProfileID, workPlanID)
	if err != nil {
		log.Printf("[ERROR] GetWorkPlanByIDHandler - failed to fetch work plan by ID: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch work plan by ID",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] GetWorkPlanByIDHandler - work plan fetched successfully, work Plan ID: %s", workPlanIDStr)
	c.JSON(http.StatusOK, resp)
}

// ==============Work Task==============

// CreateWorkTaskHandler godoc
// @ID CreateWorkTaskHandler
// @Security BearerToken
// @Summary Create a new work task
// @Description Create a new work task under a specific work plan
// @Tags Work-Plan-And-Work-Task
// @Produce json
// @Param work_plan_id path string true "Work Plan ID"
// @Param payload body dto.WorkTaskRequest true "Work Task payload"
// @Success 201 {object} dto.WorkTaskPayload "Work task created successfully"
// @Failure 400 {object} dto.Error "Invalid input or request payload"
// @Failure 500 {object} dto.Error "Failed to create work task"
// @Router /api/task/create/{work_plan_id} [post]
func (h *WorkPlanAndWorkTaskHandler) CreateWorkTaskHandler(c *gin.Context) {
	planParam := c.Param("work_plan_id")

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	var req dto.WorkTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] CreateWorkTaskHandler - bind JSON error: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request body",
			Detail:  publicDetail(err)})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateWorkTaskHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateWorkTaskHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	workPlanID, err := uuid.Parse(planParam)
	if err != nil {
		log.Printf("[ERROR] CreateWorkTaskHandler - invalid work plan ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid work plan ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.WorkPlanAndWorkTaskService.CreateWorkTask(userID, userID, companyID, workPlanID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] CreateWorkTaskHandler - create failed: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to create work task",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] CreateWorkTaskHandler - work task created successfully")
	c.JSON(http.StatusCreated, resp)
}

// UpdateWorkTaskHandler godoc
// @ID UpdateWorkTaskHandler
// @Security BearerToken
// @Summary Update a work task
// @Description Update an existing work task under a specific work plan
// @Tags Work-Plan-And-Work-Task
// @Produce json
// @Param work_plan_id path string true "Work Plan ID"
// @Param task_id path string true "Task ID"
// @Param payload body dto.WorkTaskRequest true "Updated Work Task payload"
// @Success 200 {object} dto.WorkTaskPayload "Work task updated successfully"
// @Failure 400 {object} dto.Error "Invalid input, work plan ID, or task ID"
// @Failure 500 {object} dto.Error "Failed to update work task"
// @Router /api/task/update/{work_plan_id}/{task_id} [put]
func (h *WorkPlanAndWorkTaskHandler) UpdateWorkTaskHandler(c *gin.Context) {
	planParam := c.Param("work_plan_id")
	planTask := c.Param("task_id")

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	var req dto.WorkTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] UpdateWorkTaskHandler - invalid request body: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request body",
			Detail:  publicDetail(err),
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateWorkTaskHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateWorkTaskHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	workPlanID, err := uuid.Parse(planParam)
	if err != nil {
		log.Printf("[ERROR] UpdateWorkTaskHandler - invalid work plan ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid work plan ID",
			Detail:  publicDetail(err),
		})
		return
	}

	taskID, err := uuid.Parse(planTask)
	if err != nil {
		log.Printf("[ERROR] UpdateWorkTaskHandler - invalid task ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid task ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.WorkPlanAndWorkTaskService.UpdateWorkTask(userID, userID, companyID, workPlanID, taskID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] UpdateWorkTaskHandler - update failed: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to update work task",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] UpdateWorkTaskHandler: work task updated successfully")
	c.JSON(http.StatusOK, resp)
}

// DeleteWorkTaskHandler godoc
// @ID DeleteWorkTaskHandler
// @Security BearerToken
// @Summary Delete a work task
// @Description Delete an existing work task under a specific work plan
// @Tags Work-Plan-And-Work-Task
// @Produce json
// @Param work_plan_id path string true "Work Plan ID"
// @Param task_id path string true "Task ID"
// @Success 200 {object} dto.Success "Work task deleted successfully"
// @Failure 400 {object} dto.Error "Invalid work plan ID or task ID"
// @Failure 500 {object} dto.Error "Failed to delete work task"
// @Router /api/task/delete/{work_plan_id}/{task_id} [delete]
func (h *WorkPlanAndWorkTaskHandler) DeleteWorkTaskHandler(c *gin.Context) {
	planParam := c.Param("work_plan_id")
	planTask := c.Param("task_id")

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteWorkTaskHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteWorkTaskHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}
	workPlanID, err := uuid.Parse(planParam)
	if err != nil {
		log.Printf("[ERROR] DeleteWorkTaskHandler - invalid work plan ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid work plan ID",
			Detail:  publicDetail(err),
		})
		return
	}
	taskID, err := uuid.Parse(planTask)
	if err != nil {
		log.Printf("[ERROR] DeleteWorkTaskHandler - invalid task ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid task ID",
			Detail:  publicDetail(err),
		})
		return
	}

	err = h.WorkPlanAndWorkTaskService.DeleteWorkTask(userID, companyID, workPlanID, taskID, ipAddress)
	if err != nil {
		log.Printf("[ERROR] DeleteWorkTaskHandler - failed to delete work task: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to delete work task",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DeleteWorkTaskHandler - work task deleted successfully")
	c.JSON(http.StatusOK, dto.Success{
		Message: "Work task deleted successfully",
	})
}

// DataWorkTasksHandler godoc
// @ID DataWorkTasksHandler
// @Summary Get all work tasks of a work plan
// @Description Retrieve all work tasks under a specific work plan
// @Tags Work-Plan-And-Work-Task
// @Security BearerToken
// @Produce json
// @Param work_plan_id path string true "Work Plan ID"
// @Success 200 {object} dto.DataWorkTask "List of work tasks fetched successfully"
// @Failure 400 {object} dto.Error "Invalid user ID, company ID, or work plan ID"
// @Failure 500 {object} dto.Error "Failed to retrieve work tasks"
// @Router /api/task/data/{work_plan_id} [get]
func (h *WorkPlanAndWorkTaskHandler) DataWorkTasksHandler(c *gin.Context) {
	planParam := c.Param("work_plan_id")

	ctx := c.Request.Context()

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] DataWorkTasksHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DataWorkTasksHandler - invalid company Profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}
	workPlanID, err := uuid.Parse(planParam)
	if err != nil {
		log.Printf("[ERROR] DataWorkTasksHandler - invalid work plan ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid work plan ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.WorkPlanAndWorkTaskService.DataWorkTask(ctx, userID, companyID, workPlanID)
	if err != nil {
		log.Printf("[ERROR] DataWorkTasksHandler - failed to retrieve work tasks: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to retrieve work tasks",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DataWorkTasksHandler - work tasks retrieved successfully")
	c.JSON(http.StatusOK, dto.DataWorkTask{
		Count: resp.Count,
		Data:  resp.Data,
	})
}

// DetailWorkTaskHandler godoc
// @ID DetailWorkTaskHandler
// @Security BearerToken
// @Summary Get work task by ID
// @Description Retrieve a single work task under a specific work plan
// @Tags Work-Plan-And-Work-Task
// @Produce json
// @Param work_plan_id path string true "Work Plan ID"
// @Param task_id path string true "Task ID"
// @Success 200 {object} dto.WorkTaskPayload "Work task fetched successfully"
// @Failure 400 {object} dto.Error "Invalid user ID, company ID, work plan ID, or task ID"
// @Failure 404 {object} dto.Error "Work task not found"
// @Router /api/task/detail/{work_plan_id}/{task_id} [get]
func (h *WorkPlanAndWorkTaskHandler) DetailWorkTaskHandler(c *gin.Context) {
	ctx := c.Request.Context()
	planParam := c.Param("work_plan_id")
	taskParam := c.Param("task_id")

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] DetailWorkTaskHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DetailWorkTaskHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}
	workPlanID, err := uuid.Parse(planParam)
	if err != nil {
		log.Printf("[ERROR] DetailWorkTaskHandler - invalid work plan ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid work plan ID",
			Detail:  publicDetail(err),
		})
		return
	}
	taskID, err := uuid.Parse(taskParam)
	if err != nil {
		log.Printf("[ERROR] DetailWorkTaskHandler - invalid task ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid task ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.WorkPlanAndWorkTaskService.DetailWorkTask(ctx, userID, companyID, workPlanID, taskID)
	if err != nil {
		log.Printf("[ERROR] DetailWorkTaskHandler - failed to retrieve work task: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusNotFound, dto.Error{
			Message: "work task not found",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DetailWorkTaskHandler - work task retrieved successfully")
	c.JSON(http.StatusOK, resp)
}
