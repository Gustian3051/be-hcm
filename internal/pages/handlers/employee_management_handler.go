package handlers

import (
	"fmt"
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type EmployeeManagementHandler struct {
	EmployeeManagementService services.EmployeeManagementServiceInterface
}

func NewEmployeeManagementHandler(employeeManagementService services.EmployeeManagementServiceInterface) *EmployeeManagementHandler {
	return &EmployeeManagementHandler{
		EmployeeManagementService: employeeManagementService,
	}
}

// CreateEmployeeHandler godoc
// @ID CreateEmployeeHandler
// @Security BearerToken
// @Summary Create a new employee
// @Description Create a new employee within the authenticated user's company.
// @Tags Employee-Management
// @Accept json
// @Produce json
// @Param payload body dto.EmployeeRequest true "Employee creation request"
// @Success 200 {object} dto.EmployeePayload "Employee created successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or parameters"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/employee/create [post]
func (h *EmployeeManagementHandler) CreateEmployeeHandler(c *gin.Context) {
	var req dto.EmployeeRequest

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateEmployeeHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateEmployeeHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] CreateEmployeeHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.EmployeeManagementService.CreateEmployee(userID, companyProfileID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] CreateEmployeeHandler - failed to create employee: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to create employee",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] CreateEmployeeHandler - created employee successfully")
	c.JSON(http.StatusOK, resp)
}

// UpdateEmployeeHandler godoc
// @ID UpdateEmployeeHandler
// @Summary Update an employee
// @Description Update an employee's information within the authenticated user's company.
// @Security BearerToken
// @Tags Employee-Management
// @Accept json
// @Produce json
// @Param payload body dto.EmployeeRequest true "Employee update request"
// @Param employee_id path string true "Employee ID (UUID)"
// @Success 200 {object} dto.EmployeePayload "Employee updated successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or parameters"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/employee/update/{employee_id} [put]
func (h *EmployeeManagementHandler) UpdateEmployeeHandler(c *gin.Context) {
	var req dto.EmployeeRequest
	param := c.Param("employee_id")

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateEmployeeHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	employeeID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] UpdateEmployeeHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateEmployeeHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] UpdateEmployeeHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.EmployeeManagementService.UpdateEmployee(userID, employeeID, companyProfileID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] UpdateEmployeeHandler - failed to update employee: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to update employee",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] UpdateEmployeeHandler - updated employee successfully")
	c.JSON(http.StatusOK, resp)
}

// DeleteEmployeeHandler godoc
// @ID DeleteEmployeeHandler
// @Security BearerToken
// @Summary Delete an employee
// @Description Delete an employee from the authenticated user's company by employee ID.
// @Tags Employee-Management
// @Accept json
// @Produce json
// @Param employee_id path string true "Employee ID (UUID)"
// @Success 200 {object} dto.Success "Employee deleted successfully"
// @Failure 400 {object} dto.Error "Invalid request parameters"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/employee/delete/{employee_id} [delete]
func (h *EmployeeManagementHandler) DeleteEmployeeHandler(c *gin.Context) {
	param := c.Param("employee_id")

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	// Parse userID
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteEmployeeHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	// Parse companyProfileID
	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteEmployeeHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	// Parse employeeID
	employeeID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] DeleteEmployeeHandler - invalid employeeID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  publicDetail(err),
		})
		return
	}

	err = h.EmployeeManagementService.DeleteEmployee(userID, employeeID, companyProfileID, ipAddress)
	if err != nil {
		log.Printf("[ERROR] DeleteEmployeeHandler - failed to delete employee: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to delete employee",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DeleteEmployeeHandler - deleted employee ID %s by user %s in company %s",
		param, userIDStr, companyIDStr)

	c.JSON(http.StatusOK, dto.Success{
		Message: fmt.Sprintf("Employee %s deleted successfully", param),
	})
}

// DataEmployeesHandler godoc
// @ID DataEmployeesHandler
// @Summary Get all employees
// @Description Retrieve all employees for the authenticated user's company.
// @Security BearerToken
// @Tags Employee-Management
// @Accept json
// @Produce json
// @Success 200 {object} dto.DataEmployee "List of employees"
// @Failure 400 {object} dto.Error "Invalid user ID or company ID"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/employee/data [get]
func (h *EmployeeManagementHandler) DataEmployeesHandler(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] GetAllEmployeesHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] GetAllEmployeesHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.EmployeeManagementService.DataEmployee(c.Request.Context(), userID, companyProfileID)
	if err != nil {
		log.Printf("[ERROR] GetAllEmployeesHandler - failed to get employees: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to get employees",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] GetAllEmployeesHandler - fetched employees for user %s in company %s", userIDStr, companyIDStr)
	c.JSON(http.StatusOK, dto.DataEmployee{
		Count: resp.Count,
		Data:  resp.Data,
	})
}

// DetailEmployeeHandler godoc
// @ID DetailEmployeeHandler
// @Summary Get employee detail
// @Description Retrieve detailed information of a specific employee by employee ID
// @Tags Employee-Management
// @Security BearerToken
// @Accept json
// @Produce json
// @Param employee_id path string true "Employee ID"
// @Success 200 {object} dto.EmployeePayload "Employee detail retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid employee ID or company ID"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 404 {object} dto.Error "Employee not found"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/employee/detail/{employee_id} [get]
func (h *EmployeeManagementHandler) DetailEmployeeHandler(c *gin.Context) {
	ctx := c.Request.Context()
	param := c.Param("employee_id")

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DetailEmployeeHandler - invalid company ID format: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company id format",
			Detail:  publicDetail(err),
		})
		return
	}

	employeeID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] DetailEmployeeHandler - invalid parameter employee ID format: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee id format",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.EmployeeManagementService.DetailEmployee(ctx, employeeID, companyID)
	if err != nil {
		if err.Error() == "employee not found" {
			log.Printf("[WARN] DetailEmployeeHandler - employee not found: %v", err)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "employee not found",
				Detail:  publicDetail(err),
			})
			return
		}

		log.Printf("[ERROR] DetailEmployeeHandler - failed to get employee: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to get employee",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DetailEmployeeHandler - fetched employee %s for company %s", param, companyIDStr)
	c.JSON(http.StatusOK, resp)
}

// GenerateEmployeeTemplateHandler godoc
// @ID GenerateEmployeeTemplateHandler
// @Summary Generate employee template
// @Description Generate an Excel template for bulk employee import
// @Security BearerToken
// @Tags Employee-Management
// @Accept json
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Success 200 {file} file "Employee template generated successfully"
// @Failure 400 {object} dto.Error "Invalid company ID, user ID, or employee ID"
// @Failure 500 {object} dto.Error "Failed to generate template"
// @Router /api/employee/template [get]
func (h *EmployeeManagementHandler) GenerateEmployeeTemplateHandler(c *gin.Context) {
	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	userIDStr := middleware.GetUserID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] GenerateEmployeeTemplateHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  publicDetail(err),
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] GenerateEmployeeTemplateHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	fileBuffer, err := h.EmployeeManagementService.GenerateEmployeeTemplate(userID, companyProfileID, ipAddress)
	if err != nil {
		log.Printf("[ERROR] GenerateEmployeeTemplateHandler - failed to generate employee template: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to generate employee template",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] GenerateEmployeeTemplateHandler - generated employee template for company %s", companyProfileIDStr)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=EmployeeTemplate.xlsx")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/octet-stream", fileBuffer.Bytes())
}

// ImportEmployeesHandler godoc
// @ID ImportEmployeesHandler
// @Summary Import Employees from Excel
// @Description Import multiple employees into the company database using an Excel (.xlsx) file.
// @Tags Employee-Management
// @Security BearerToken
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Excel file to import (.xlsx)"
// @Success 200 {object} dto.EmployeePayload "Employees imported successfully"
// @Failure 400 {object} dto.Error "Invalid file or UUID"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 500 {object} dto.Error "Failed to import employees"
// @Router /api/employee/import [post]
func (h *EmployeeManagementHandler) ImportEmployeesHandler(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		log.Printf("[ERROR] ImportEmployeesHandler - missing file: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "file is required",
			Detail:  publicDetail(err),
		})
		return
	}

	if fileHeader.Size > 5<<20 {
		c.JSON(http.StatusBadRequest, dto.Error{Message: "file is larger than 5 MB"})
		return
	}

	src, err := fileHeader.Open()
	if err != nil {
		log.Printf("[ERROR] ImportEmployeesHandler - failed to open uploaded file: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to open uploaded file",
			Detail:  publicDetail(err),
		})
		return
	}
	defer func() {
		if cerr := src.Close(); cerr != nil {
			log.Printf("[WARN] ImportEmployeesHandler - failed to close file: %v", cerr)
		}
	}()

	userIDStr := middleware.GetUserID(c)
	companyProfileIDStr := middleware.GetCompanyProfileID(c)

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] ImportEmployeesHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] ImportEmployeesHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	result, err := h.EmployeeManagementService.ImportEmployees(
		userID, companyProfileID, ipAddress, src,
	)
	if err != nil {
		log.Printf("[ERROR] ImportEmployeesHandler - failed to import employees: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to import employees",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] ImportEmployeesHandler - successfully imported employees for company %s (file: %s)", companyProfileIDStr, fileHeader.Filename)

	c.JSON(http.StatusOK, result)
}

// ExportEmployeesHandler godoc
// @ID ExportEmployeesHandler
// @Summary Export Employees to Excel
// @Description Export all employees belonging to the authenticated company as an Excel (.xlsx) file.
// @Tags Employee-Management
// @Security BearerToken
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Success 200 {file} file "Employees exported successfully"
// @Failure 400 {object} dto.Error "Invalid company profile ID"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 500 {object} dto.Error "Failed to export employees"
// @Router /api/employee/export [get]
func (h *EmployeeManagementHandler) ExportEmployeesHandler(c *gin.Context) {
	ctx := c.Request.Context()
	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	if companyProfileIDStr == "" {
		log.Println("[ERROR] ExportEmployeesHandler - missing companyProfileID in context")
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "missing company profile ID",
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] ExportEmployeesHandler - invalid companyProfileID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  publicDetail(err),
		})
		return
	}

	buf, err := h.EmployeeManagementService.ExportEmployees(ctx, companyProfileID)
	if err != nil {
		log.Printf("[ERROR] ExportEmployeesHandler - failed to export employees: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to export employees",
			Detail:  publicDetail(err),
		})
		return
	}

	fileName := fmt.Sprintf("employees_%s.xlsx", time.Now().Format("20060102_150405"))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")

	if _, err := c.Writer.Write(buf.Bytes()); err != nil {
		log.Printf("[ERROR] ExportEmployeesHandler - failed to write response: %v", err)
	}
}

// // SearchEmployeesHandler godoc
// // @ID SearchEmployeesHandler
// // @Summary Search Employees
// // @Description Search employees by name, email, or other attributes using a query string.
// // @Tags Employee-Management
// // @Security BearerToken
// // @Accept json
// // @Produce json
// // @Param q query string true "Search query (e.g. employee name, email)"
// // @Success 200 {object} dto.DataEmployee "List of matching employees"
// // @Failure 400 {object} dto.Error "Invalid request parameters or missing query"
// // @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// // @Failure 500 {object} dto.Error "Failed to search employees"
// // @Router /api/employee/search [get]
// func (h *EmployeeManagementHandler) SearchEmployeesHandler(c *gin.Context) {
// 	searchQuery := strings.TrimSpace(c.Query("q"))
// 	if searchQuery == "" {
// 		log.Println("[WARN] SearchEmployeesHandler - empty search query")
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "query parameter 'q' is required",
// 		})
// 		return
// 	}

// 	if len(searchQuery) < 2 {
// 		log.Printf("[WARN] SearchEmployeesHandler - query too short: %q", searchQuery)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "search query must be at least 2 characters long",
// 		})
// 		return
// 	}

// 	userIDStr := middleware.GetUserID(c)
// 	companyProfileIDStr := middleware.GetCompanyProfileID(c)

// 	userID, err := uuid.Parse(userIDStr)
// 	if err != nil {
// 		log.Printf("[ERROR] SearchEmployeesHandler - invalid user ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid user ID",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	companyProfileID, err := uuid.Parse(companyProfileIDStr)
// 	if err != nil {
// 		log.Printf("[ERROR] SearchEmployeesHandler - invalid company profile ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid company profile ID",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	resp, err := h.EmployeeManagementService.SearchEmployees(userID, companyProfileID, searchQuery)
// 	if err != nil {
// 		log.Printf("[ERROR] SearchEmployeesHandler - failed to search employees: %v", err)
// 		c.JSON(http.StatusInternalServerError, dto.Error{
// 			Message: "failed to search employees",
// 			Detail:  publicDetail(err),
// 		})
// 		return
// 	}

// 	log.Printf("[INFO] SearchEmployeesHandler - found %d employees for query %q", resp.Count, searchQuery)
// 	c.JSON(http.StatusOK, dto.DataEmployee{
// 		Count: resp.Count,
// 		Data:  resp.Data,
// 	})
// }
