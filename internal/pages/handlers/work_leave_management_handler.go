package handlers

import (
	"errors"
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type WorkLeaveManagementHandler struct {
	WorkLeaveManagementService services.WorkLeaveManagementServiceInterface
}

func NewWorkLeaveManagementHandler(workLeaveManagementService services.WorkLeaveManagementServiceInterface) *WorkLeaveManagementHandler {
	return &WorkLeaveManagementHandler{
		WorkLeaveManagementService: workLeaveManagementService,
	}
}

// DetailWorkLeaveHandler godoc
// @ID detailWorkLeaveHandler
// @Security BearerToken
// @Summary Get work leave detail
// @Description Retrieve detailed information of a specific work leave by its ID for a company
// @Tags Work-Leave-Management
// @Produce json
// @Param work_leave_id path string true "Work Leave ID"
// @Success 200 {object} dto.WorkLeavePayload "Work leave detail retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid company or work leave ID"
// @Failure 500 {object} dto.Error "Failed to get work leave"
// @Router /api/work-leave-management/detail/{work_leave_id} [get]
func (h *WorkLeaveManagementHandler) DetailWorkLeaveHandler(c *gin.Context) {
	ctx := c.Request.Context()
	companyIDStr := middleware.GetCompanyProfileID(c)
	workLeaveIDStr := c.Param("work_leave_id")

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company id format",
			Detail:  publicDetail(err),
		})
		return
	}

	workLeaveID, err := uuid.Parse(workLeaveIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid work leave id format",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.WorkLeaveManagementService.DetailWorkLeave(ctx, companyID, workLeaveID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to get work leave",
			Detail:  publicDetail(err),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ApproveOrRejectWorkLeaveHandler godoc
// @ID approveOrRejectWorkLeaveHandler
// @Security BearerToken
// @Summary Approve or reject a work leave
// @Description Approve or reject a specific work leave request
// @Tags Work-Leave-Management
// @Accept json
// @Produce json
// @Param work_leave_id path string true "Work Leave ID (UUID)"
// @Param request body dto.ApproveWorkLeaveRequest true "Approve or reject payload"
// @Success 200 {object} dto.WorkLeavePayload "Work leave approved or rejected successfully"
// @Failure 400 {object} dto.Error "Invalid user, company, or work leave ID / invalid request body"
// @Failure 500 {object} dto.Error "Failed to approve or reject work leave"
// @Router /api/work-leave-management/approved/{work_leave_id} [put]
func (h *WorkLeaveManagementHandler) ApproveOrRejectWorkLeaveHandler(c *gin.Context) {
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(middleware.GetUserID(c))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	employeeID, err := uuid.Parse(middleware.GetEmployeeID(c))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(middleware.GetCompanyProfileID(c))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  publicDetail(err),
		})
		return
	}

	workLeaveID, err := uuid.Parse(c.Param("work_leave_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid work leave ID",
			Detail:  publicDetail(err),
		})
		return
	}

	var req dto.ApproveWorkLeaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request body",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf(
		"[INFO] Approve request: user=%s company=%s workLeave=%s status=%s",
		userID, companyProfileID, workLeaveID, req.Status,
	)

	resp, err := h.WorkLeaveManagementService.
		ApproveWorkLeave(userID, employeeID, companyProfileID, workLeaveID, req, ipAddress)

	if err != nil {
		if respondKnownError(c, err) {
			return
		}

		switch {
		case errors.Is(err, services.ErrSelfApproval),
			errors.Is(err, services.ErrInsufficientAuthority):
			c.JSON(http.StatusForbidden, dto.Error{
				Message: err.Error(),
			})
			return

		case errors.Is(err, services.ErrInvalidStatus),
			errors.Is(err, services.ErrRejectReasonRequired):
			c.JSON(http.StatusBadRequest, dto.Error{
				Message: err.Error(),
			})
			return

		case errors.Is(err, services.ErrLeaveBalanceExhausted):
			c.JSON(http.StatusConflict, dto.Error{
				Message: err.Error(),
			})
			return

		default:
			log.Printf("[ERROR] approve failed: %v", err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to approve or reject",
				Detail:  publicDetail(err),
			})
			return
		}
	}

	log.Printf("[INFO] Work leave processed successfully")
	c.JSON(http.StatusOK, resp)
}

// DataWorkLeavesHandler godoc
// @ID dataWorkLeavesHandler
// @Security BearerToken
// @Summary List all work leaves
// @Description Retrieve all work leave records for the authenticated company
// @Tags Work-Leave-Management
// @Produce json
// @Success 200 {object} dto.DataWorkLeave "Work leaves fetched successfully"
// @Failure 400 {object} dto.Error "Invalid company profile ID"
// @Failure 500 {object} dto.Error "Failed to fetch work leaves"
// @Router /api/work-leave-management/data [get]
func (h *WorkLeaveManagementHandler) DataWorkLeavesHandler(c *gin.Context) {
	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] GetAllWorkLeavesHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  publicDetail(err),
		})
		return
	}

	ctx := c.Request.Context()
	workLeaves, err := h.WorkLeaveManagementService.DataWorkLeave(ctx, companyProfileID)
	if err != nil {
		log.Printf("[ERROR] GetAllWorkLeavesHandler - failed to fetch work leaves: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch work leaves",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] GetAllWorkLeavesHandler - work leaves fetched successfully")
	c.JSON(http.StatusOK, workLeaves)
}
