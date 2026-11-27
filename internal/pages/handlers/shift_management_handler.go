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

type ShiftHandler struct {
	ShiftService services.ShiftServiceInterface
}

func NewShiftHandler(shiftService services.ShiftServiceInterface) *ShiftHandler {
	return &ShiftHandler{
		ShiftService: shiftService,
	}
}

// GetWorkDaysHandler godoc
// @ID GetWorkDays
// @Security BearerToken
// @Summary Get work days
// @Description Retrieve work days for the authenticated company
// @Tags Shift-Management
// @Produce json
// @Success 200 {object} dto.WorkDayData "Work days fetched successfully"
// @Failure 400 {object} dto.Error "Invalid companyProfileID"
// @Failure 500 {object} dto.Error "Failed to fetch work days"
// @Router /api/shift/work-days [get]
// ShiftHandler
func (h *ShiftHandler) GetWorkDaysHandler(c *gin.Context) {
	ctx := c.Request.Context()
	companyIDStr := middleware.GetCompanyProfileID(c)
	userIDStr := middleware.GetUserID(c)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] GetWorkDaysHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] GetWorkDaysHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	data, err := h.ShiftService.GetWorkDays(ctx, userID, companyProfileID)
	if err != nil {
		log.Printf("[ERROR] GetWorkDaysHandler - failed to fetch work days: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch work days",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] GetWorkDaysHandler - work days count: %d", data.Count)
	c.JSON(http.StatusOK, data)
}

// CreateShiftHandler godoc
// @ID CreateShiftHandler
// @Security BearerToken
// @Tags Shift-Management
// @Summary Create a new shift
// @Description Create a new shift for the authenticated company
// @Accept json
// @Produce json
// @Param payload body dto.ShiftRequest true "Shift payload"
// @Success 201 {object} dto.ShiftInfo "Shift created successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or IDs"
// @Failure 500 {object} dto.Error "Failed to create shift"
// @Router /api/shift/create [post]
func (h *ShiftHandler) CreateShiftHandler(c *gin.Context) {

	ctx := c.Request.Context()

	var req dto.ShiftRequest

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateShiftHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateShiftHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] CreateShiftHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.ShiftService.CreateShift(ctx, userID, companyProfileID, req, ipAddress)
	if err != nil {
		if respondKnownError(c, err) {
			return
		}
		log.Printf("[ERROR] CreateShiftHandler - failed to create shift: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to create shift",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] CreateShiftHandler - shift created successfully by user ID: %s, company ID: %s", userIDStr, companyIDStr)
	c.JSON(http.StatusCreated, resp)
}

// UpdateShiftHandler godoc
// @ID UpdateShiftHandler
// @Security BearerToken
// @Summary Update a shift
// @Description Update an existing shift by ID
// @Tags Shift-Management
// @Accept json
// @Produce json
// @Param shift_id path string true "Shift ID"
// @Param payload body dto.ShiftRequest true "Shift payload"
// @Success 200 {object} dto.ShiftInfo "Shift updated successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or IDs"
// @Failure 500 {object} dto.Error "Failed to update shift"
// @Router /api/shift/update/{shift_id} [put]

// func (h *ShiftHandler) UpdateShiftHandler(c *gin.Context) {
// 	param := c.Param("shift_id")

// 	userIDStr := middleware.GetUserID(c)
// 	companyIDStr := middleware.GetCompanyProfileID(c)
// 	ipAddress := c.ClientIP()
// 	if ipAddress == "" {
// 		ipAddress = "unknown"
// 	}

// 	userID, err := uuid.Parse(userIDStr)
// 	if err != nil {
// 		log.Printf("[ERROR] UpdateShiftHandler - invalid user ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid user ID",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	companyProfileID, err := uuid.Parse(companyIDStr)
// 	if err != nil {
// 		log.Printf("[ERROR] UpdateShiftHandler - invalid company ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid company ID",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	shiftID, err := uuid.Parse(param)
// 	if err != nil {
// 		log.Printf("[ERROR] UpdateShiftHandler - invalid parameter shift ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid shift ID",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	var req dto.ShiftRequest
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		log.Printf("[ERROR] UpdateShiftHandler - failed to bind JSON: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid request payload",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	resp, err := h.ShiftService.UpdateShift(userID, companyProfileID, shiftID, req, ipAddress)
// 	if err != nil {
// 		log.Printf("[ERROR] UpdateShiftHandler - failed to update shift: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "failed to update shift",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	log.Printf("[INFO] UpdateShiftHandler - shift updated successfully, shift ID: %s, company ID: %s", param, companyIDStr)
// 	c.JSON(http.StatusOK, resp)
// }

// DeleteShiftHandler godoc
// @ID DeleteShiftHandler
// @Security BearerToken
// @Summary Delete a shift
// @Description Delete a shift by ID for the authenticated company
// @Tags Shift-Management
// @Param shift_id path string true "Shift ID"
// @Produce json
// @Success 200 {object} dto.Success "Shift deleted successfully"
// @Failure 400 {object} dto.Error "Invalid shift ID or company ID"
// @Failure 500 {object} dto.Error "Failed to delete shift"
// @Router /api/shift/delete/{shift_id} [delete]
func (h *ShiftHandler) DeleteShiftHandler(c *gin.Context) {
	param := c.Param("shift_id")

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		if respondKnownError(c, err) {
			return
		}
		log.Printf("[ERROR] DeleteShiftHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteShiftHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	shiftID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] DeleteShiftHandler - invalid parameter shift ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid shift ID",
			Detail:  publicDetail(err),
		})
		return
	}

	if err := h.ShiftService.DeleteShift(userID, companyID, shiftID, ipAddress); err != nil {
		if respondKnownError(c, err) {
			return
		}
		log.Printf("[ERROR] DeleteShiftHandler - failed to delete shift: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: " failed to delete shift",
			Detail:  publicDetail(err)})
		return
	}

	c.JSON(http.StatusOK, dto.Success{
		Message: "shift deleted successfully",
	})
}

// DataShiftHandler godoc
// @ID DataShiftHandler
// @Security BearerToken
// @Summary Get all shifts
// @Description Retrieve all shifts for the authenticated company
// @Tags Shift-Management
// @Produce json
// @Success 200 {object} dto.DataShift "List of shifts retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid company ID"
// @Failure 500 {object} dto.Error "Failed to fetch shifts"
// @Router /api/shift/data [get]
func (h *ShiftHandler) DataShiftHandler(c *gin.Context) {
	ctx := c.Request.Context()
	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DataShiftHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.ShiftService.DataShift(ctx, companyID)
	if err != nil {
		log.Printf("[ERROR] DataShiftHandler - failed to fetch shifts: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch shifts",
			Detail:  publicDetail(err)})
		return
	}

	log.Printf("[INFO] DataShiftHandler - shifts fetched successfully, company ID: %s", companyIDStr)
	c.JSON(http.StatusOK, dto.DataShift{
		Count: resp.Count,
		Data:  resp.Data,
	})
}

// // DetailShiftHandler godoc
// // @ID DetailShiftHandler
// // @Security BearerToken
// // @Summary Get shift detail
// // @Description Retrieve detailed information about a specific shift by ID
// // @Tags Shift-Management
// // @Produce json
// // @Param shift_id path string true "Shift ID"
// // @Success 200 {object} dto.ShiftInfo "Shift retrieved successfully"
// // @Failure 400 {object} dto.Error "Invalid company ID or shift ID"
// // @Failure 404 {object} dto.Error "Shift not found"
// // @Router /api/shift/detail/{shift_id} [get]
// func (h *ShiftHandler) DetailShiftHandler(c *gin.Context) {
// 	param := c.Param("shift_id")

// 	ctx := c.Request.Context()
// 	companyIDStr := middleware.GetCompanyProfileID(c)
// 	companyID, err := uuid.Parse(companyIDStr)
// 	if err != nil {
// 		log.Printf("[ERROR] DetailShiftHandler - invalid company ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid company ID",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	shiftID, err := uuid.Parse(param)
// 	if err != nil {
// 		log.Printf("[ERROR] DetailShiftHandler - invalid parameter shift ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid shift ID",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	resp, err := h.ShiftService.DetailShift(ctx, companyID, shiftID)
// 	if err != nil {
// 		log.Printf("[ERROR] DetailShiftHandler - failed to get shift: %v", err)
// 		c.JSON(http.StatusNotFound, dto.Error{
// 			Message: "shift not found",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	log.Printf("[INFO] DetailShiftHandler - shift retrieved successfully, shift ID: %s, company ID: %s", shiftID, companyIDStr)
// 	c.JSON(http.StatusOK, resp)
// }

// GetAssignedShiftDataHandler godoc
// @ID GetAssignedShiftData
// @Security BearerToken
// @Summary Get shift assignment data
// @Description Returns all shifts along with assigned employees within a company.
// @Tags Shift-Management
// @Produce json
// @Success 200 {object} dto.DataAssignShift "Assigned shift data"
// @Failure 400 {object} dto.Error "Invalid request parameters"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/shift/assigned/data [get]

// func (h *ShiftHandler) GetAssignedShiftDataHandler(c *gin.Context) {
// 	ctx := c.Request.Context()

// 	userIDStr := middleware.GetUserID(c)
// 	userID, err := uuid.Parse(userIDStr)
// 	if err != nil {
// 		log.Printf("[ERROR] GetAssignedShiftDataHandler - invalid user ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid user ID",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	companyIDStr := middleware.GetCompanyProfileID(c)
// 	companyID, err := uuid.Parse(companyIDStr)
// 	if err != nil {
// 		log.Printf("[ERROR] GetAssignedShiftDataHandler - invalid company ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid company ID",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	resp, err := h.ShiftService.DataAssignedShift(ctx, companyID)
// 	if err != nil {
// 		log.Printf("[ERROR] GetAssignedShiftDataHandler - failed to get assigned shift data: %v", err)
// 		c.JSON(http.StatusInternalServerError, dto.Error{
// 			Message: "failed to get assigned shift data",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	log.Printf("[INFO] GetAssignedShiftDataHandler - user '%s' retrieved assigned shift data", userID)
// 	c.JSON(http.StatusOK, resp)
// }

// GetRollingShiftRulesHandler godoc
// @ID GetRollingShiftRulesHandler
// @Security BearerToken
// @Tags Rolling-Shift
// @Summary Get rolling shift rules for the authenticated company
// @Description Retrieve all rolling shift rules for a company
// @Produce json
// @Success 200 {array} dto.RollingShiftRuleInfo "List of rolling shift rules"
// @Failure 400 {object} dto.Error "Invalid company ID"
// @Failure 500 {object} dto.Error "Failed to fetch rolling shift rules"
// @Router /api/rolling-shift-rules/data [get]
func (h *ShiftHandler) GetRollingShiftRulesHandler(c *gin.Context) {
	companyIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.ShiftService.GetRollingShiftRules(c.Request.Context(), companyProfileID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch rolling shift rules",
			Detail:  publicDetail(err),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// CreateRollingShiftRuleHandler godoc
// @ID CreateRollingShiftRuleHandler
// @Security BearerToken
// @Tags Shift-Management
// @Summary Create a new rolling shift rule
// @Description Create a rolling shift rule with patterns and optional department assignment
// @Accept json
// @Produce json
// @Param payload body dto.RollingShiftRuleRequest true "Rolling Shift Rule Request"
// @Success 201 {object} dto.RollingShiftRuleInfo "Created rolling shift rule"
// @Failure 400 {object} dto.Error "Invalid request payload"
// @Failure 409 {object} dto.Error "Rolling shift rule already exists"
// @Failure 500 {object} dto.Error "Failed to create rolling shift rule"
// @Router /api/shift/rolling-shift-rules/create [post]
func (h *ShiftHandler) CreateRollingShiftRuleHandler(c *gin.Context) {
	var req dto.RollingShiftRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] CreateRollingShiftRuleHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Println("[ERROR] CreateRollingShiftRuleHandler - invalid user ID:", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Println("[ERROR] CreateRollingShiftRuleHandler - invalid company ID:", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	resp, err := h.ShiftService.CreateRollingShiftRule(userID, companyProfileID, req, ipAddress)
	if err != nil {
		if respondKnownError(c, err) {
			return
		}
		if strings.Contains(err.Error(), "already exists") {
			log.Println("[ERROR] CreateRollingShiftRuleHandler - rolling shift rule already exists:", err)
			c.JSON(http.StatusConflict, dto.Error{
				Message: err.Error(),
			})
			return
		}
		log.Println("[ERROR] CreateRollingShiftRuleHandler - failed to create rolling shift rule:", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to create rolling shift rule",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] CreateRollingShiftRuleHandler - rolling shift rule created successfully, rule ID: %s, company ID: %s", resp.ID, companyIDStr)
	c.JSON(http.StatusCreated, resp)
}

// UpdateRollingShiftRuleHandler godoc
// @ID UpdateRollingShiftRuleHandler
// @Security BearerToken
// @Tags Shift-Management
// @Summary Update an existing rolling shift rule
// @Description Update rolling shift rule, patterns, and department assignment
// @Accept json
// @Produce json
// @Param ruleId path string true "Rolling Shift Rule ID"
// @Param payload body dto.RollingShiftRuleRequest true "Rolling Shift Rule Request"
// @Success 200 {object} dto.RollingShiftRuleInfo "Updated rolling shift rule"
// @Failure 400 {object} dto.Error "Invalid request"
// @Failure 404 {object} dto.Error "Rolling shift rule not found"
// @Failure 500 {object} dto.Error "Failed to update rolling shift rule"
// @Router /api/shift/rolling-shift-rules/update/{rule_id} [put]
func (h *ShiftHandler) UpdateRollingShiftRuleHandler(c *gin.Context) {
	var req dto.RollingShiftRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("[ERROR] UpdateRollingShiftRuleHandler - invalid request payload:", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	ruleID, err := uuid.Parse(c.Param("rule_id"))
	if err != nil {
		log.Println("[ERROR] UpdateRollingShiftRuleHandler - invalid rolling shift rule ID:", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid rolling shift rule ID",
			Detail:  publicDetail(err),
		})
		return
	}

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Println("[ERROR] UpdateRollingShiftRuleHandler - invalid user ID:", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Println("[ERROR] UpdateRollingShiftRuleHandler - invalid company ID:", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	resp, err := h.ShiftService.UpdateRollingShiftRule(userID, ruleID, companyProfileID, req, ipAddress)
	if err != nil {
		if respondKnownError(c, err) {
			return
		}
		if strings.Contains(err.Error(), "not found") {
			log.Println("[ERROR] UpdateRollingShiftRuleHandler - rolling shift rule not found:", err)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: err.Error(),
			})
			return
		}
		log.Println("[ERROR] UpdateRollingShiftRuleHandler - failed to update rolling shift rule:", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to update rolling shift rule",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Println("[INFO] UpdateRollingShiftRuleHandler - rolling shift rule updated successfully, rule ID:", ruleID)
	c.JSON(http.StatusOK, resp)
}

// DeleteRollingShiftRuleHandler godoc
// @ID DeleteRollingShiftRuleHandler
// @Security BearerToken
// @Tags Shift-Management
// @Summary Delete a rolling shift rule
// @Description Delete rolling shift rule and its patterns
// @Param ruleId path string true "Rolling Shift Rule ID"
// @Produce json
// @Success 200  {object} dto.Success "Successfully deleted"
// @Failure 400 {object} dto.Error "Invalid rolling shift rule ID"
// @Failure 404 {object} dto.Error "Rolling shift rule not found"
// @Failure 500 {object} dto.Error "Failed to delete rolling shift rule"
// @Router /api/shift/rolling-shift-rules/delete/{rule_id} [delete]
func (h *ShiftHandler) DeleteRollingShiftRuleHandler(c *gin.Context) {
	ruleID, err := uuid.Parse(c.Param("rule_id"))
	if err != nil {
		log.Println("[ERROR] DeleteRollingShiftRuleHandler - invalid rolling shift rule ID:", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid rolling shift rule ID",
			Detail:  publicDetail(err),
		})
		return
	}

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Println("[ERROR] DeleteRollingShiftRuleHandler - invalid user ID:", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Println("[ERROR] DeleteRollingShiftRuleHandler - invalid company ID:", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	if err := h.ShiftService.DeleteRollingShiftRule(userID, ruleID, companyProfileID, ipAddress); err != nil {
		if respondKnownError(c, err) {
			return
		}
		if strings.Contains(err.Error(), "not found") {
			log.Println("[ERROR] DeleteRollingShiftRuleHandler - rolling shift rule not found:", err)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: err.Error(),
			})
			return
		}
		log.Println("[ERROR] DeleteRollingShiftRuleHandler - failed to delete rolling shift rule:", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to delete rolling shift rule",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Println("[INFO] DeleteRollingShiftRuleHandler - rolling shift rule deleted successfully")
	c.JSON(http.StatusOK, dto.Success{
		Message: "shift deleted successfully",
	})
}
