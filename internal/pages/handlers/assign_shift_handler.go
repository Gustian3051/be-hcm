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

type AssignShiftHandler struct {
	AssignShiftService services.AssignShiftServiceInterface
}

func NewAssignShiftHandler(assignShiftService services.AssignShiftServiceInterface) *AssignShiftHandler {
	return &AssignShiftHandler{
		AssignShiftService: assignShiftService,
	}
}

// AssignShiftToEmployeesHandler godoc
// @ID AssignShiftToEmployees
// @Security BearerToken
// @Summary Assign or switch shift for multiple employees
// @Description Assign or switch employees' active shift within the authenticated company.
// @Tags Shift-Management
// @Accept json
// @Produce json
// @Param payload body dto.AssignShiftRequest true "Shift assignment request"
// @Success 200 {object} dto.AssignShiftData "Shift assignment results"
// @Failure 400 {object} dto.Error "Invalid request payload or parameters"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/shift/assign-shift [post]
func (h *AssignShiftHandler) AssignShiftToEmployeesHandler(c *gin.Context) {
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}
	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] AssignShiftToEmployeesHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}
	companyIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] AssignShiftToEmployeesHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}
	ctx := c.Request.Context()
	var req dto.AssignShiftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] AssignShiftToEmployeesHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  err.Error(),
		})
		return
	}
	if len(req.EmployeeIDs) == 0 {
		log.Println("[ERROR] AssignShiftToEmployeesHandler - employeeIds cannot be empty")
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "employeeIds cannot be empty",
			Detail:  "at least one employee must be selected",
		})
		return
	}
	resp, err := h.AssignShiftService.AssignShiftToEmployees(ctx, userID, companyProfileID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] AssignShiftToEmployeesHandler - failed to assign shift: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to assign shift to employees",
			Detail:  err.Error(),
		})
		return
	}
	log.Printf("[INFO] AssignShiftToEmployeesHandler - assigned shift '%s' to %d employees (userID: %s, companyID: %s)", req.ShiftID, len(req.EmployeeIDs), userIDStr, companyIDStr)
	c.JSON(http.StatusOK, resp)
}

// SwitchShiftForEmployeesHandler godoc
// @ID SwitchShiftForEmployees
// @Security BearerToken
// @Summary Switch employees from one shift to another
// @Description Move employees from an existing active shift (fromShiftID) to a new shift (toShiftID) within the authenticated company.
// @Tags Shift-Management
// @Accept json
// @Produce json
// @Param payload body dto.SwitchShiftRequest true "Shift switch request"
// @Success 200 {object} dto.AssignShiftData "Shift switch results"
// @Failure 400 {object} dto.Error "Invalid request payload or parameters"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/shift/switch-shift [post]
func (h *AssignShiftHandler) SwitchShiftForEmployeesHandler(c *gin.Context) {
	var req dto.SwitchShiftRequest

	ctx := c.Request.Context()

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	// Parse User ID
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] SwitchShiftHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	// Parse Company ID
	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] SwitchShiftHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	// Bind JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] SwitchShiftHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  err.Error(),
		})
		return
	}

	// Validate employee list
	if len(req.EmployeeIDs) == 0 {
		log.Println("[ERROR] SwitchShiftHandler - employeeIds cannot be empty")
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "employeeIds cannot be empty",
			Detail:  "at least one employee must be selected",
		})
		return
	}

	// Validate shift IDs
	if req.FromShiftID == "" || req.ToShiftID == "" {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid shift IDs",
			Detail:  "fromShiftID and toShiftID are required",
		})
		return
	}

	if req.FromShiftID == req.ToShiftID {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid shift IDs",
			Detail:  "fromShiftID and toShiftID cannot be the same",
		})
		return
	}

	// Call service
	resp, err := h.AssignShiftService.SwitchShiftForEmployees(ctx, userID, companyProfileID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] SwitchShiftHandler - failed to switch shift: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to switch shift for employees",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] SwitchShiftHandler - switched shift from '%s' to '%s' for %d employees (userID: %s, companyID: %s)",
		req.FromShiftID, req.ToShiftID, len(req.EmployeeIDs), userIDStr, companyIDStr)

	c.JSON(http.StatusOK, resp)
}

// RemoveEmployeeFromShiftHandler godoc
// @ID RemoveEmployeeFromShift
// @Security BearerToken
// @Summary Remove active shift from employees
// @Description Remove or clear active shift assignment for one or more employees in the same company.
// @Tags Shift-Management
// @Accept json
// @Produce json
// @Param payload body dto.RemoveShiftRequest true "Remove shift request"
// @Success 200 {object} dto.AssignShiftData "Shift removal results"
// @Failure 400 {object} dto.Error "Invalid request payload or parameters"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/shift/remove-shift [post]
func (h *AssignShiftHandler) RemoveEmployeeFromShiftHandler(c *gin.Context) {
	var req dto.RemoveShiftRequest
	ctx := c.Request.Context()

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	// Validate User ID
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] RemoveEmployeeFromShiftHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	// Validate Company ID
	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] RemoveEmployeeFromShiftHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	// Validate Body
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] RemoveEmployeeFromShiftHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  err.Error(),
		})
		return
	}

	if len(req.EmployeeIDs) == 0 {
		log.Println("[ERROR] RemoveEmployeeFromShiftHandler - employeeIds cannot be empty")
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "employeeIds cannot be empty",
			Detail:  "at least one employee must be specified",
		})
		return
	}

	// Call Service
	resp, err := h.AssignShiftService.RemoveEmployeeFromShift(
		ctx,
		userID,
		companyProfileID,
		req,
		ipAddress,
	)

	if err != nil {
		log.Printf("[ERROR] RemoveEmployeeFromShiftHandler - failed to remove employee shift: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to remove employee shift",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] RemoveEmployeeFromShiftHandler - removed employee shift from %d employees (userID: %s, companyID: %s)", len(req.EmployeeIDs), userIDStr, companyIDStr)
	c.JSON(http.StatusOK, resp)
}

// GetAllShiftAssignmentsHandler godoc
// @ID GetAllShiftAssignments
// @Security BearerToken
// @Summary Get all shift assignment history
// @Description Retrieve all shift assignment and switch records for the authenticated company, ordered by newest first.
// @Tags Shift-Management
// @Produce json
// @Success 200 {object} dto.AssignShiftData "List of all shift assignments"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/shift/assignments [get]
func (h *AssignShiftHandler) GetAllShiftAssignmentsHandler(c *gin.Context) {
	ctx := c.Request.Context()

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] GetAllShiftAssignmentsHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.AssignShiftService.GetAllShiftAssignments(ctx, companyProfileID)
	if err != nil {
		log.Printf("[ERROR] GetAllShiftAssignmentsHandler - failed to fetch shift assignments: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch shift assignments",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] GetAllShiftAssignmentsHandler - user '%s' retrieved shift assignments (companyID: %s)", companyIDStr, companyIDStr)
	c.JSON(http.StatusOK, resp)
}
