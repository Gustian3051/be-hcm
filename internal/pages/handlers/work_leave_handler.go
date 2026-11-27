package handlers

import (
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type WorkLeaveHandler struct {
	WorkLeaveService services.WorkLeaveServiceInterface
}

func NewWorkLeaveHandler(workLeaveService services.WorkLeaveServiceInterface) *WorkLeaveHandler {
	return &WorkLeaveHandler{
		WorkLeaveService: workLeaveService,
	}
}

// CreateWorkLeaveHandler godoc
// @ID CreateWorkLeaveHandler
// @Security BearerToken
// @Summary Create a work leave
// @Description Create a new work leave request for the authenticated employee
// @Tags Work-Leave
// @Accept json
// @Produce json
// @Param request body dto.CreateWorkLeaveRequest true "Work leave request payload"
// @Success 200 {object} dto.WorkLeavePayload "Work leave created successfully"
// @Failure 400 {object} dto.Error "Invalid user, employee, or company ID / invalid request body"
// @Failure 500 {object} dto.Error "Failed to create work leave"
// @Router /api/work-leave/{employee_id}/create [post]
func (h *WorkLeaveHandler) CreateWorkLeaveHandler(c *gin.Context) {
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateWorkLeaveHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	param := c.Param("employee_id")
	employeeID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] CreateWorkLeaveHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  publicDetail(err),
		})
		return
	}

	authenticatedEmployeeID, err := uuid.Parse(middleware.GetEmployeeID(c))
	if err != nil || authenticatedEmployeeID != employeeID {
		c.JSON(http.StatusForbidden, dto.Error{Message: "cannot create leave for another employee"})
		return
	}

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateWorkLeaveHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  publicDetail(err),
		})
		return
	}

	ctx := c.Request.Context()
	var req dto.CreateWorkLeaveRequest
	if err := c.ShouldBind(&req); err != nil {
		log.Printf("[ERROR] CreateWorkLeaveHandler - invalid request body: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request body",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.WorkLeaveService.CreateWorkLeave(ctx, userID, employeeID, companyID, req, ipAddress)
	if err != nil {
		if respondKnownError(c, err) {
			return
		}
		log.Println("[ERROR] CreateWorkLeaveHandler - failed to create work leave:", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to create work leave",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] CreateWorkLeaveHandler - work leave created successfully")
	c.JSON(http.StatusOK, resp)
}

// HistoryWorkLeaveEmployeeHandler godoc
// @ID HistoryWorkLeaveEmployeeHandler
// @Tags Work-Leave
// @Summary Get work leave history of an employee
// @Description Retrieve the work leave history of the authenticated employee
// @Security BearerToken
// @Produce json
// @Param employee_id path string true "Employee ID (UUID)"
// @Success 200 {object} dto.DataWorkLeave "Work leave history fetched successfully"
// @Failure 400 {object} dto.Error "Invalid user, employee, or company ID"
// @Failure 500 {object} dto.Error "Failed to fetch work leave history"
// @Router /api/work-leave/history/{employee_id} [get]
func (h *WorkLeaveHandler) HistoryWorkLeaveEmployeeHandler(c *gin.Context) {

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Println("[ERROR] HistoryWorkLeaveEmployeeHandler - invalid parameter company ID:", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	param := c.Param("employee_id")
	employeeID, err := uuid.Parse(param)
	if err != nil {
		log.Println("[ERROR] HistoryWorkLeaveEmployeeHandler - invalid parameter employee ID:", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  publicDetail(err),
		})
		return
	}

	authenticatedEmployeeID, err := uuid.Parse(middleware.GetEmployeeID(c))
	if err != nil || authenticatedEmployeeID != employeeID {
		c.JSON(http.StatusForbidden, dto.Error{Message: "cannot access another employee's leave history"})
		return
	}

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Println("[ERROR] HistoryWorkLeaveEmployeeHandler - invalid user ID:", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.WorkLeaveService.HistoryWorkLeaveEmployee(c.Request.Context(), userID, employeeID, companyID)
	if err != nil {
		log.Println("[ERROR] HistoryWorkLeaveEmployeeHandler - failed to fetch work leave history:", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch work leave history",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Println("[INFO] HistoryWorkLeaveEmployeeHandler - work leave history fetched successfully")
	c.JSON(http.StatusOK, resp)
}

// DataLeaveTicketEmployeeHandler godoc
// @ID DataLeaveTicketEmployeeHandler
// @Security BearerToken
// @Summary Get leave ticket summary
// @Description Retrieve leave ticket summary (used vs max) for the authenticated employee
// @Tags Work-Leave
// @Produce json
// @Param employee_id path string true "Employee ID (UUID)"
// @Success 200 {object} dto.LeaveBalanceInfo "Leave ticket summary fetched successfully"
// @Failure 400 {object} dto.Error "Invalid employee or company ID"
// @Failure 500 {object} dto.Error "Failed to fetch leave tickets"
// @Router /api/work-leave/leave-balance/{employee_id} [get]
func (h *WorkLeaveHandler) DataLeaveTicketEmployeeHandler(c *gin.Context) {

	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] DataLeaveTicketEmployeeHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  publicDetail(err),
		})
		return
	}

	param := c.Param("employee_id")
	employeeID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] DataLeaveTicketEmployeeHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  publicDetail(err),
		})
		return
	}

	authenticatedEmployeeID, err := uuid.Parse(middleware.GetEmployeeID(c))
	if err != nil || authenticatedEmployeeID != employeeID {
		c.JSON(http.StatusForbidden, dto.Error{Message: "cannot access another employee's leave balance"})
		return
	}

	ctx := c.Request.Context()
	year := time.Now().Year()
	resp, err := h.WorkLeaveService.GetLeaveBalanceByEmployeeID(ctx, companyProfileID, employeeID, year)
	if err != nil {
		log.Printf("[ERROR] DataLeaveTicketEmployeeHandler - failed to fetch leave balance: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch leave balance",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DataLeaveTicketEmployeeHandler - leave balance fetched successfully for employee %s", employeeID)
	c.JSON(http.StatusOK, resp)
}
