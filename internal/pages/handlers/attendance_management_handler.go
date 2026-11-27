package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"net/http"
)

type AttendanceManagementHandler struct {
	AttendanceManagementService services.AttendanceManagementServiceInterface
}

func NewAttendanceManagementHandler(attendanceManagementService services.AttendanceManagementServiceInterface) *AttendanceManagementHandler {
	return &AttendanceManagementHandler{
		AttendanceManagementService: attendanceManagementService,
	}
}

// DataAttendanceHandler godoc
// @ID DataAttendanceManagementHandler
// @Summary Get all attendance records by company
// @Description Retrieve a list of all employee attendance records associated with the authenticated company profile.
// @Tags Attendance-Management
// @Security BearerToken
// @Accept json
// @Produce json
// @Success 200 {object} dto.DataAttendance "List of attendance records retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid or missing company ID"
// @Failure 401 {object} dto.Error "Unauthorized access"
// @Failure 500 {object} dto.Error "Failed to fetch attendance records"
// @Router /api/attendance/data [get]
func (h *AttendanceManagementHandler) DataAttendanceHandler(c *gin.Context) {
	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DataAttendanceHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.AttendanceManagementService.DataAttendance(c.Request.Context(), companyID)
	if err != nil {
		log.Printf("[ERROR] DataAttendanceHandler - failed to fetch attendance records: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch attendance records",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DataAttendanceHandler - fetched %d attendance records for company %s", resp.Count, companyID)
	c.JSON(http.StatusOK, resp)
}

// // SearchAttendanceHandler godoc
// // @ID SearchAttendanceHandler
// // @Summary Search attendance records
// // @Description Search and filter employee attendance records by name, date, type, or status for the authenticated company.
// // @Tags Attendance-Management
// // @Security BearerToken
// // @Accept json
// // @Produce json
// // @Param q query string false "Search keyword (e.g., employee name)"
// // @Param date query string false "Filter by date (format: 2006-01-02)"
// // @Param type query string false "Filter by attendance type (e.g., check-in, check-out)"
// // @Param status query string false "Filter by attendance status (e.g., present, late, absent)"
// // @Success 200 {object} dto.DataAttendance "Filtered attendance records retrieved successfully"
// // @Failure 400 {object} dto.Error "Invalid or missing company profile ID"
// // @Failure 401 {object} dto.Error "Unauthorized access"
// // @Failure 500 {object} dto.Error "Failed to search attendance records"
// // @Router /api/attendance/search [get]
// func (h *AttendanceManagementHandler) SearchAttendanceHandler(c *gin.Context) {
// 	searchQuery := c.Query("q")
// 	dateStr := c.Query("date")
// 	attendanceType := c.Query("type")
// 	status := c.Query("status")

// 	companyProfileIDStr := middleware.GetCompanyProfileID(c)
// 	companyProfileID, err := uuid.Parse(companyProfileIDStr)
// 	if err != nil {
// 		log.Printf("[ERROR] SearchAttendanceHandler - invalid company profile ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid company profile ID",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	if dateStr != "" {
// 		if _, err := time.Parse("2006-01-02", dateStr); err != nil {
// 			log.Printf("[ERROR] SearchAttendanceHandler - invalid date format: %v", err)
// 			c.JSON(http.StatusBadRequest, dto.Error{
// 				Message: "invalid date format",
// 				Detail:  "use format yyyy-mm-dd (e.g., 2025-11-10)",
// 			})
// 			return
// 		}
// 	}

// 	resp, err := h.AttendanceManagementService.SearchAttendanceEmployee(
// 		companyProfileID,
// 		searchQuery,
// 		dateStr,
// 		attendanceType,
// 		status,
// 	)
// 	if err != nil {
// 		log.Printf("[ERROR] SearchAttendanceHandler - failed to search attendance: %v", err)
// 		c.JSON(http.StatusInternalServerError, dto.Error{
// 			Message: "failed to search attendance records",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	log.Printf(
// 		"[INFO] SearchAttendanceHandler - found %d attendance records (query='%s', date='%s', type='%s', status='%s')",
// 		resp.Count, searchQuery, dateStr, attendanceType, status,
// 	)

// 	c.JSON(http.StatusOK, dto.DataAttendance{
// 		Count: resp.Count,
// 		Data:  resp.Data,
// 	})
// }

// // FilterAttendanceByMonthHandler godoc
// // @ID FilterAttendanceByMonthHandler
// // @Summary Filter attendance records by month and year
// // @Description Retrieve employee attendance records for a specific month and year within a company.
// // @Tags Attendance-Management
// // @Security BearerToken
// // @Accept json
// // @Produce json
// // @Param month query int true "Month (1–12)"
// // @Param year query int true "Year (e.g., 2025)"
// // @Success 200 {object} dto.DataAttendance "Attendance records filtered successfully"
// // @Failure 400 {object} dto.Error "Invalid company profile ID or invalid month/year parameter"
// // @Failure 401 {object} dto.Error "Unauthorized access"
// // @Failure 500 {object} dto.Error "Failed to filter attendance by month"
// // @Router /api/attendance/filter-month [get]
// func (h *AttendanceManagementHandler) FilterAttendanceByMonthHandler(c *gin.Context) {
// 	monthStr := c.Query("month")
// 	yearStr := c.Query("year")

// 	companyProfileIDStr := middleware.GetCompanyProfileID(c)
// 	companyProfileID, err := uuid.Parse(companyProfileIDStr)
// 	if err != nil {
// 		log.Printf("[ERROR] FilterAttendanceByMonthHandler - invalid company profile ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid company profile ID",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	month, err := strconv.Atoi(monthStr)
// 	if err != nil {
// 		log.Printf("[ERROR] FilterAttendanceByMonthHandler - invalid month format: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid month parameter",
// 			Detail:  "month must be an integer between 1 and 12",
// 		})
// 		return
// 	}

// 	year, err := strconv.Atoi(yearStr)
// 	if err != nil {
// 		log.Printf("[ERROR] FilterAttendanceByMonthHandler - invalid year format: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid year parameter",
// 			Detail:  "year must be a valid integer",
// 		})
// 		return
// 	}

// 	if month < 1 || month > 12 || year <= 0 {
// 		log.Printf("[ERROR] FilterAttendanceByMonthHandler - invalid range: month=%d year=%d", month, year)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid month or year value",
// 			Detail:  "month must be 1–12 and year must be a positive integer",
// 		})
// 		return
// 	}

// 	resp, err := h.AttendanceManagementService.FilterAttendanceByMonth(companyProfileID, month, year)
// 	if err != nil {
// 		log.Printf("[ERROR] FilterAttendanceByMonthHandler - failed to filter attendance: %v", err)
// 		c.JSON(http.StatusInternalServerError, dto.Error{
// 			Message: "failed to filter attendance by month",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	log.Printf("[INFO] FilterAttendanceByMonthHandler - found %d records for %04d-%02d", resp.Count, year, month)
// 	c.JSON(http.StatusOK, dto.DataAttendance{
// 		Count: resp.Count,
// 		Data:  resp.Data,
// 	})
// }

// // DownloadAttendancesHandler godoc
// // @ID DownloadAttendancesHandler
// // @Summary Download employee attendance records
// // @Description Download attendance data for a company within a specific date range or filter, in PDF or CSV format.
// // @Tags Attendance-Management
// // @Security BearerToken
// // @Accept json
// // @Produce application/pdf
// // @Produce text/csv
// // @Param startDate query string false "Start date (format: 2006-01-02)"
// // @Param endDate query string false "End date (format: 2006-01-02)"
// // @Param format query string true "Download format (pdf or csv)" Enums(pdf, csv)
// // @Success 200 {file} file "Attendance data file (PDF or CSV)"
// // @Failure 400 {object} dto.Error "Invalid company ID or invalid request query"
// // @Failure 401 {object} dto.Error "Unauthorized access"
// // @Failure 500 {object} dto.Error "Failed to download attendance data"
// // @Router /api/attendance/download [get]
// func (h *AttendanceManagementHandler) DownloadAttendancesHandler(c *gin.Context) {
// 	var req dto.AttendanceDownloadRequest

// 	companyIDStr := middleware.GetCompanyProfileID(c)
// 	companyID, err := uuid.Parse(companyIDStr)
// 	if err != nil {
// 		log.Printf("[ERROR] DownloadAttendancesHandler - invalid company ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid company ID",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	if err := c.ShouldBindQuery(&req); err != nil {
// 		log.Printf("[ERROR] DownloadAttendancesHandler - invalid query parameters: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid request query parameters",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	if req.Format != "pdf" && req.Format != "csv" {
// 		log.Printf("[ERROR] DownloadAttendancesHandler - invalid format: %s", req.Format)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid format, must be 'pdf' or 'csv'",
// 		})
// 		return
// 	}

// 	data, filename, err := h.AttendanceManagementService.DownloadAttendances(companyID, &req)
// 	if err != nil {
// 		log.Printf("[ERROR] DownloadAttendancesHandler - failed to generate download: %v", err)
// 		c.JSON(http.StatusInternalServerError, dto.Error{
// 			Message: "failed to generate attendance file",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	contentType := "application/pdf"
// 	if req.Format == "csv" {
// 		contentType = "text/csv"
// 	}

// 	c.Header("Content-Disposition", "attachment; filename="+filename)
// 	c.Data(http.StatusOK, contentType, data)

// 	log.Printf("[INFO] DownloadAttendancesHandler - attendance data downloaded successfully as %s for company ID: %s", req.Format, companyID)
// }
