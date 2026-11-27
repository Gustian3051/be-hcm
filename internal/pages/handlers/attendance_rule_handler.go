package handlers

import (
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AttendanceRuleHandler struct {
	AttendanceRuleService services.AttendanceRuleServiceInterface
}

func NewAttendanceRuleHandler(attendanceRuleService services.AttendanceRuleServiceInterface) *AttendanceRuleHandler {
	return &AttendanceRuleHandler{
		AttendanceRuleService: attendanceRuleService,
	}
}

// GetAttendanceRuleHandler godoc
// @ID GetAttendanceRuleHandler
// @Security BearerToken
// @Tags Attendance-Rule
// @Summary Get attendance rule for the authenticated company
// @Description Retrieve the company's attendance rule (only one rule per company)
// @Produce json
// @Success 200 {object} dto.AttendanceRuleInfo "Attendance rule found"
// @Success 204 "No attendance rule exists"
// @Failure 400 {object} dto.Error "Invalid company ID"
// @Failure 500 {object} dto.Error "Failed to fetch attendance rule"
// @Router /api/attendance-rule/data [get]
func (h *AttendanceRuleHandler) GetAttendanceRuleHandler(c *gin.Context) {
	companyIDStr := middleware.GetCompanyProfileID(c)

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] GetAttendanceRuleHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.AttendanceRuleService.GetAttendanceRule(companyProfileID)
	if err != nil {
		log.Printf("[ERROR] GetAttendanceRuleHandler - failed fetch: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch attendance rule",
			Detail:  publicDetail(err),
		})
		return
	}

	if resp == nil {
		c.Status(http.StatusNoContent)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// CreateAttendanceRuleHandler godoc
// @ID CreateAttendanceRuleHandler
// @Security BearerToken
// @Tags Attendance-Rule
// @Summary Create a new attendance rule
// @Description Create a new attendance rule for the authenticated company
// @Accept json
// @Produce json
// @Param payload body dto.AttendanceRuleRequest true "Attendance Rule payload"
// @Success 201 {object} dto.AttendanceRuleInfo "Attendance rule created successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or IDs"
// @Failure 500 {object} dto.Error "Failed to create attendance rule"
// @Router /api/attendance-rule/create [post]
func (h *AttendanceRuleHandler) CreateAttendanceRuleHandler(c *gin.Context) {
	var req dto.AttendanceRuleRequest

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateAttendanceRuleHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateAttendanceRuleHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] CreateAttendanceRuleHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.AttendanceRuleService.CreateAttendanceRule(userID, companyProfileID, ipAddress, req)
	if err != nil {
		if respondKnownError(c, err) {
			return
		}
		log.Printf("[ERROR] CreateAttendanceRuleHandler - failed to create attendance rule: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to create attendance rule",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] CreateAttendanceRuleHandler - attendance rule created successfully by user ID: %s, company ID: %s", userIDStr, companyIDStr)
	c.JSON(http.StatusCreated, resp)
}

// UpdateAttendanceRuleHandler godoc
// @ID UpdateAttendanceRuleHandler
// @Security BearerToken
// @Tags Attendance-Rule
// @Summary Update existing attendance rule
// @Description Update the attendance rule for the authenticated company
// @Accept json
// @Produce json
// @Param payload body dto.AttendanceRuleRequest true "Attendance Rule payload"
// @Success 200 {object} dto.AttendanceRuleInfo "Attendance rule updated successfully"
// @Failure 400 {object} dto.Error "Invalid payload or IDs"
// @Failure 404 {object} dto.Error "Attendance rule does not exist"
// @Failure 500 {object} dto.Error "Failed to update attendance rule"
// @Router /api/attendance-rule/update/{attendance_rule_id} [put]
func (h *AttendanceRuleHandler) UpdateAttendanceRuleHandler(c *gin.Context) {
	var req dto.AttendanceRuleRequest

	param := c.Param("attendance_rule_id")

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	attendanceRuleID, err := uuid.Parse(param)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid attendance rule ID",
			Detail:  publicDetail(err),
		})
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.AttendanceRuleService.UpdateAttendanceRule(userID, attendanceRuleID, companyProfileID, ipAddress, req)
	if err != nil {
		if respondKnownError(c, err) {
			return
		}
		if strings.Contains(err.Error(), "does not exist") {
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "attendance rule not found",
				Detail:  publicDetail(err),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to update attendance rule",
			Detail:  publicDetail(err),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// DeleteAttendanceRuleHandler godoc
// @ID DeleteAttendanceRuleHandler
// @Security BearerToken
// @Tags Attendance-Rule
// @Summary Delete attendance rule
// @Description Delete the attendance rule for the authenticated company
// @Produce json
// @Success 200 {object} dto.Success "Attendance rule deleted successfully"
// @Failure 400 {object} dto.Error "Invalid IDs"
// @Failure 404 {object} dto.Error "Attendance rule not found"
// @Failure 500 {object} dto.Error "Failed to delete attendance rule"
// @Router /api/attendance-rule/delete/{attendance_rule_id} [delete]
func (h *AttendanceRuleHandler) DeleteAttendanceRuleHandler(c *gin.Context) {
	param := c.Param("attendance_rule_id")

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	attendanceRuleID, err := uuid.Parse(param)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid attendance rule ID",
			Detail:  publicDetail(err),
		})
		return
	}

	err = h.AttendanceRuleService.DeleteAttendanceRule(userID, attendanceRuleID, companyProfileID, ipAddress)
	if err != nil {
		if respondKnownError(c, err) {
			return
		}
		if strings.Contains(err.Error(), "does not exist") {
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "attendance rule not found",
				Detail:  publicDetail(err),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to delete attendance rule",
			Detail:  publicDetail(err),
		})
		return
	}

	c.JSON(http.StatusOK, dto.Success{
		Message: "attendance rule deleted successfully",
	})
}
