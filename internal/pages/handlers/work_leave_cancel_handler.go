package handlers

import (
	"log"
	"net/http"

	"humadify/internal/dto"
	"humadify/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CancelWorkLeaveHandler godoc
// @Summary Cancel an own pending leave request
// @Tags Work-Leave
// @Security BearerToken
// @Success 200 {object} dto.Success
// @Router /api/work-leave/{employee_id}/cancel/{work_leave_id} [put]
func (h *WorkLeaveHandler) CancelWorkLeaveHandler(c *gin.Context) {
	employeeID, err := uuid.Parse(c.Param("employee_id"))
	if err != nil || middleware.GetEmployeeID(c) != employeeID.String() {
		c.JSON(http.StatusForbidden, dto.Error{Message: "employee ID does not match authenticated user"})
		return
	}
	userID, userErr := uuid.Parse(middleware.GetUserID(c))
	companyID, companyErr := uuid.Parse(middleware.GetCompanyProfileID(c))
	leaveID, leaveErr := uuid.Parse(c.Param("work_leave_id"))
	if userErr != nil || companyErr != nil || leaveErr != nil {
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid ID"})
		return
	}

	if err := h.WorkLeaveService.CancelWorkLeave(c.Request.Context(), userID, employeeID, companyID, leaveID, c.ClientIP()); err != nil {
		log.Printf("[ERROR] cancel work leave: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{Message: "failed to cancel work leave"})
		return
	}
	c.JSON(http.StatusOK, dto.Success{Message: "work leave cancelled"})
}
