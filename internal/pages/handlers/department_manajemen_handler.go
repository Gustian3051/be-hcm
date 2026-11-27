package handlers

import (
	"context"
	"fmt"
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DepartmentHandler struct {
	DepartmentService services.DepartmentServiceInterface
}

func NewDepartmentHandler(departmentService services.DepartmentServiceInterface) *DepartmentHandler {
	return &DepartmentHandler{
		DepartmentService: departmentService,
	}
}

// CreateDepartmentHandler godoc
// @ID CreateDepartmentHandler
// @Security BearerToken
// @Summary Create a new department
// @Description Create a new department within the authenticated user's company profile.
// @Tags Department-Management
// @Accept json
// @Produce json
// @Param body body dto.DepartmentRequest true "Department creation payload"
// @Success 201 {object} dto.DepartmentPayload "Department created successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or failed to create department"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/department/create [post]
func (h *DepartmentHandler) CreateDepartmentHandler(c *gin.Context) {
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateDepartmentHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateDepartmentHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	var req dto.DepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] CreateDepartmentHandler - failed to parse request: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.DepartmentService.CreateDepartment(userID, companyProfileID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] CreateDepartmentHandler failed to create department: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to create department",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] CreateDepartmentHandler - department created successfully, \nuserID: %s,  \ncompanyID: %s", userIDStr, companyIDStr)
	c.JSON(http.StatusCreated, resp)
}

// UpdateDepartmentHandler godoc
// @ID UpdateDepartmentHandler
// @Security BearerToken
// @Summary Update an existing department
// @Description Update department details for a specific department ID within the authenticated user's company.
// @Tags Department-Management
// @Accept json
// @Produce json
// @Param department_id path string true "Department ID (UUID)"
// @Param body body dto.DepartmentRequest true "Department update payload"
// @Success 200 {object} dto.DepartmentPayload "Department updated successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or failed to update department"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/department/update/{department_id} [put]
func (h *DepartmentHandler) UpdateDepartmentHandler(c *gin.Context) {
	param := c.Param("department_id")

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateDepartmentHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid user ID", Detail: publicDetail(err)})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateDepartmentHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid company ID", Detail: publicDetail(err)})
		return
	}

	departmentID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] UpdateDepartmentHandler - invalid department ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid parameter department ID", Detail: publicDetail(err)})
		return
	}

	var req dto.DepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] UpdateDepartmentHandler - failed to parse request: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid request payload", Detail: publicDetail(err)})
		return
	}

	resp, err := h.DepartmentService.UpdateDepartment(userID, companyProfileID, departmentID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] UpdateDepartmentHandler - failed to update department: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{Message: "failed to update department", Detail: publicDetail(err)})
		return
	}

	log.Printf("[INFO] UpdateDepartmentHandler - department updated successfully, userID: %s, companyID: %s", userIDStr, companyIDStr)
	c.JSON(http.StatusOK, resp)
}

// DeleteDepartmentHandler godoc
// @ID DeleteDepartmentHandler
// @Security BearerToken
// @Summary Delete a department
// @Description Delete a department by its ID within the authenticated user's company.
// @Tags Department-Management
// @Accept json
// @Produce json
// @Param department_id path string true "Department ID (UUID)"
// @Success 200 {object} dto.Success "Department deleted successfully"
// @Failure 400 {object} dto.Error "Invalid parameter or failed to delete department"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/department/delete/{department_id} [delete]
func (h *DepartmentHandler) DeleteDepartmentHandler(c *gin.Context) {
	param := c.Param("department_id")

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteDepartmentHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteDepartmentHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	departmentID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] DeleteDepartmentHandler - invalid parameter department ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid department ID",
			Detail:  publicDetail(err),
		})
		return
	}

	if err := h.DepartmentService.DeleteDepartment(userID, companyProfileID, departmentID, ipAddress); err != nil {
		log.Printf("[ERROR] DeleteDepartmentHandler - failed to delete department: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to delete department",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DeleteDepartmentHandler - department deleted successfully, userID: %s, companyID: %s", userIDStr, companyIDStr)
	c.JSON(http.StatusOK, dto.Success{
		Message: fmt.Sprintf("department with ID %s deleted successfully", param),
	})
}

// DataDepartmentHandler godoc
// @ID DataDepartmentHandler
// @Security BearerToken
// @Summary Get all departments
// @Description Retrieve all departments for the authenticated user's company.
// @Tags Department-Management
// @Accept json
// @Produce json
// @Success 200 {object} dto.DataDepartment "Departments fetched successfully"
// @Failure 400 {object} dto.Error "Invalid company ID"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Failed to fetch departments"
// @Router /api/department/data [get]
func (h *DepartmentHandler) DataDepartmentHandler(c *gin.Context) {
	ctx := context.Background()
	companyIDStr := middleware.GetCompanyProfileID(c)

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DataDepartmentHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.DepartmentService.DataDepartment(ctx, companyProfileID)
	if err != nil {
		log.Printf("[ERROR] DataDepartmentHandler - failed to fetch departments: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch departments",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DataDepartmentHandler - departments fetched successfully, companyID: %s", companyIDStr)
	c.JSON(http.StatusOK, resp)
}
