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

type AttendanceHandler struct {
	AttendanceService services.AttendanceServiceInterface
}

func NewAttendanceHandler(attendanceService services.AttendanceServiceInterface) *AttendanceHandler {
	return &AttendanceHandler{
		AttendanceService: attendanceService,
	}
}

// GetEmployeeActiveShiftHandler godoc
// @ID GetEmployeeActiveShiftHandler
// @Summary Get active shift for today
// @Description Retrieves the currently active and valid shift assignment details for the authenticated employee based on the current date and assigned work days.
// @Tags Attendance
// @Security BearerToken
// @Accept json
// @Produce json
// @Success 200 {object} dto.GetEmployeeShiftResponse "Successfully retrieved active shift details"
// @Failure 200 {object} nil "No active shift found for today (Empty response)"
// @Failure 400 {object} dto.Error "Invalid employee or company ID"
// @Failure 401 {object} dto.Error "Unauthorized access"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/attendance/shift/active [get]
func (h *AttendanceHandler) GetEmployeeActiveShiftHandler(c *gin.Context) {

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] GetEmployeeActiveShiftHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "Invalid user ID format",
			Detail:  publicDetail(err),
		})
		return
	}

	employeeIDStr := middleware.GetEmployeeID(c)
	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] GetEmployeeActiveShiftHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "Invalid employee ID format",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] GetEmployeeActiveShiftHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "Invalid company profile ID format",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.AttendanceService.GetEmployeeActiveShift(userID, employeeID, companyProfileID)
	if err != nil {
		log.Printf("[ERROR] GetEmployeeActiveShiftHandler - failed to retrieve active shift: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "Failed to retrieve active shift information",
			Detail:  publicDetail(err),
		})
		return
	}
	if resp == nil {
		log.Printf("[INFO] GetEmployeeActiveShiftHandler - No active shift found for employee ID: %s today", employeeID)
		c.JSON(http.StatusOK, nil)
		return
	}

	log.Printf("[INFO] GetEmployeeActiveShiftHandler - Active shift retrieved successfully for employee ID: %s", employeeID)
	c.JSON(http.StatusOK, resp)
}

// CheckInHandler godoc
// @ID CheckInHandler
// @Summary Employee check-in
// @Description Record a check-in for the authenticated employee
// @Tags Attendance
// @Security BearerToken
// @Accept json
// @Produce json
// @Param request body dto.AttendanceRequest true "Attendance check-in request payload"
// @Success 200 {object} dto.AttendanceInfo "Check-in successful"
// @Failure 400 {object} dto.Error "Invalid user, employee, or company ID / malformed request payload"
// @Failure 401 {object} dto.Error "Unauthorized access"
// @Failure 500 {object} dto.Error "Failed to record check-in"
// @Router /api/attendance/checkin [post]
func (h *AttendanceHandler) CheckInHandler(c *gin.Context) {

	var req dto.AttendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] CheckInHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid request payload", Detail: publicDetail(err)})
		return
	}

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] CheckInHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid user ID", Detail: publicDetail(err)})
		return
	}

	employeeIDStr := middleware.GetEmployeeID(c)
	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] CheckInHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid employee ID", Detail: publicDetail(err)})
		return
	}

	requestedEmployeeID, err := uuid.Parse(req.EmployeeID)
	if err != nil || requestedEmployeeID != employeeID {
		c.JSON(http.StatusForbidden, dto.Error{Message: "employee ID does not match authenticated user"})
		return
	}

	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] CheckInHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid company profile ID", Detail: publicDetail(err)})
		return
	}

	resp, err := h.AttendanceService.CheckInAttendance(userID, employeeID, companyProfileID, req)
	if err != nil {
		log.Printf("[ERROR] CheckInHandler - failed to check-in: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{Message: "failed to check-in", Detail: publicDetail(err)})
		return
	}

	log.Printf("[INFO] CheckInHandler - check-in successful for employee ID: %s", employeeID)
	c.JSON(http.StatusOK, resp)
}

// CheckOutHandler godoc
// @ID CheckOutHandler
// @Summary Employee check-out
// @Description Record a check-out for the authenticated employee
// @Tags Attendance
// @Security BearerToken
// @Accept json
// @Produce json
// @Param request body dto.AttendanceRequest true "Attendance check-out request payload"
// @Success 200 {object} dto.AttendanceInfo "Check-out successful"
// @Failure 400 {object} dto.Error "Invalid user, employee, or company ID / malformed request payload"
// @Failure 401 {object} dto.Error "Unauthorized access"
// @Failure 500 {object} dto.Error "Failed to record check-out"
// @Router /api/attendance/checkout [post]
func (h *AttendanceHandler) CheckOutHandler(c *gin.Context) {

	var req dto.AttendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] CheckOutHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid request payload", Detail: publicDetail(err)})
		return
	}

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] CheckOutHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid user ID", Detail: publicDetail(err)})
		return
	}

	employeeIDStr := middleware.GetEmployeeID(c)
	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] CheckOutHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid employee ID", Detail: publicDetail(err)})
		return
	}

	requestedEmployeeID, err := uuid.Parse(req.EmployeeID)
	if err != nil || requestedEmployeeID != employeeID {
		c.JSON(http.StatusForbidden, dto.Error{Message: "employee ID does not match authenticated user"})
		return
	}

	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] CheckOutHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid company profile ID", Detail: publicDetail(err)})
		return
	}

	resp, err := h.AttendanceService.CheckOutAttendance(userID, employeeID, companyProfileID, req)
	if err != nil {
		log.Printf("[ERROR] CheckOutHandler - failed to check-out: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{Message: "failed to check-out", Detail: publicDetail(err)})
		return
	}

	log.Printf("[INFO] CheckOutHandler - check-out successful for employee ID: %s", employeeID)
	c.JSON(http.StatusOK, resp)
}

// HistoryAttendanceHandler godoc
// @ID HistoryAttendanceHandler
// @Summary Get employee attendance history
// @Description Retrieve attendance history for the authenticated employee within an optional date range.
// @Tags Attendance
// @Security BearerToken
// @Accept json
// @Produce json
// @Param startDate query string false "Start date filter (format: 2006-01-02)"
// @Param endDate query string false "End date filter (format: 2006-01-02)"
// @Success 200 {array} dto.DataAttendance "Attendance history retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid employee/company ID or date format"
// @Failure 401 {object} dto.Error "Unauthorized access"
// @Failure 500 {object} dto.Error "Failed to fetch attendance history"
// @Router /api/attendance/{employee_id}/history [get]
func (h *AttendanceHandler) HistoryAttendanceHandler(c *gin.Context) {

	param := c.Param("employee_id")
	employeeID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] HistoryAttendanceHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  publicDetail(err),
		})
		return
	}

	authenticatedEmployeeID, err := uuid.Parse(middleware.GetEmployeeID(c))
	if err != nil || authenticatedEmployeeID != employeeID {
		c.JSON(http.StatusForbidden, dto.Error{Message: "cannot access another employee's attendance history"})
		return
	}

	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] HistoryAttendanceHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.AttendanceService.GetAttendanceHistory(c.Request.Context(), employeeID, companyProfileID)
	if err != nil {
		log.Printf("[ERROR] HistoryAttendanceHandler - failed to fetch attendance history: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch attendance history",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] HistoryAttendanceHandler - attendance history fetched successfully for employee ID: %s", employeeID)
	c.JSON(http.StatusOK, resp)
}
