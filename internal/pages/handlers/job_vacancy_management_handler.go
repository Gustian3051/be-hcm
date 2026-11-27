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

type JobVacancyManagementHandler struct {
	JobVacancyManagementService services.JobVacancyManagementServiceInterface
}

func NewJobVacancyManagementHandler(jobVacancyManagementHandler services.JobVacancyManagementServiceInterface) *JobVacancyManagementHandler {
	return &JobVacancyManagementHandler{
		JobVacancyManagementService: jobVacancyManagementHandler,
	}
}

// CreateJobVacancyHandler godoc
// @ID CreateJobVacancyHandler
// @Security BearerToken
// @Summary Create a new job vacancy
// @Description Create a job vacancy with picture and qualifications
// @Tags Job-Vacancy-Management
// @Accept multipart/form-data
// @Param title formData string true "Job title"
// @Param description formData string true "Job description"
// @Param picture formData file true "Job image"
// @Param qualification formData []string true "List of qualifications"
// @Produce json
// @Success 201 {object} dto.JobVacancyInfo "Job vacancy created successfully"
// @Failure 400 {object} dto.Error "Invalid payload, missing picture, or qualifications"
// @Failure 500 {object} dto.Error "Failed to create job vacancy"
// @Router /api/job-vacancy/create [post]
func (h *JobVacancyManagementHandler) CreateJobVacancyHandler(c *gin.Context) {
	var req dto.JobVacancyRequest

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	userIDStr := middleware.GetUserID(c)
	employeeIDStr := middleware.GetEmployeeID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid user ID", Detail: publicDetail(err)})
		return
	}
	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid employee ID", Detail: publicDetail(err)})
		return
	}
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid company ID", Detail: publicDetail(err)})
		return
	}

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	resp, err := h.JobVacancyManagementService.CreateJobVacancy(userID, employeeID, companyID, &req, ipAddress)
	if err != nil {
		if respondKnownError(c, err) {
			return
		}
		log.Printf("[ERROR] CreateJobVacancyHandler - failed to create job vacancy: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to create job vacancy",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] CreateJobVacancyHandler - job vacancy created successfully")
	c.JSON(http.StatusCreated, resp)
}

// UpdateJobVacancyHandler godoc
// @ID UpdateJobVacancyHandler
// @Security BearerToken
// @Summary Update an existing job vacancy
// @Description Update a job vacancy including optional picture and qualifications
// @Tags Job-Vacancy-Management
// @Accept multipart/form-data
// @Param job_vacancy_id path string true "Job vacancy ID"
// @Param title formData string false "Job title"
// @Param description formData string false "Job description"
// @Param picture formData file false "Job image"
// @Param qualification formData []string false "List of qualifications"
// @Produce json
// @Success 200 {object} dto.JobVacancyInfo "Job vacancy updated successfully"
// @Failure 400 {object} dto.Error "Invalid payload or job vacancy ID"
// @Failure 500 {object} dto.Error "Failed to update job vacancy"
// @Router /api/job-vacancy/update/{job_vacancy_id} [put]
func (h *JobVacancyManagementHandler) UpdateJobVacancyHandler(c *gin.Context) {
	var req dto.JobVacancyRequest

	jobIDStr := c.Param("job_vacancy_id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid job vacancy ID",
			Detail:  publicDetail(err),
		})
		return
	}

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	userIDStr := middleware.GetUserID(c)
	employeeIDStr := middleware.GetEmployeeID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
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

	resp, err := h.JobVacancyManagementService.UpdateJobVacancy(userID, employeeID, companyID, jobID, &req, ipAddress)
	if err != nil {
		if respondKnownError(c, err) {
			return
		}
		log.Printf("[ERROR] UpdateJobVacancyHandler - failed to update job vacancy: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to update job vacancy",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] UpdateJobVacancyHandler - job vacancy updated successfully")
	c.JSON(http.StatusOK, resp)
}

// DeleteJobVacancyHandler godoc
// @ID DeleteJobVacancyHandler
// @Summary Delete a job vacancy
// @Description Delete a job vacancy by ID
// @Security BearerToken
// @Tags Job-Vacancy-Management
// @Param job_vacancy_id path string true "Job vacancy ID"
// @Produce json
// @Success 200 {object} dto.Success "Job vacancy deleted successfully"
// @Failure 400 {object} dto.Error "Invalid job vacancy ID or UUIDs"
// @Failure 500 {object} dto.Error "Failed to delete job vacancy"
// @Router /api/job-vacancy/delete/{job_vacancy_id} [delete]
func (h *JobVacancyManagementHandler) DeleteJobVacancyHandler(c *gin.Context) {
	jobIDStr := c.Param("job_vacancy_id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid job vacancy ID",
			Detail:  publicDetail(err),
		})
		return
	}

	userIDStr := middleware.GetUserID(c)
	employeeIDStr := middleware.GetEmployeeID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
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

	if err := h.JobVacancyManagementService.DeleteJobVacancy(userID, employeeID, companyID, jobID, ipAddress); err != nil {
		if respondKnownError(c, err) {
			return
		}
		log.Printf("[ERROR] DeleteJobVacancyHandler - failed to delete job vacancy: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to delete job vacancy",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DeleteJobVacancyHandler - job vacancy deleted successfully")
	c.JSON(http.StatusOK, dto.Success{
		Message: "job vacancy deleted successfully",
	})
}

// DataJobVacancyHandler godoc
// @ID DataJobVacancyHandler
// @Security BearerToken
// @Tags Job-Vacancy-Management
// @Summary Get all job vacancies
// @Description Retrieve all job vacancies for the authenticated company
// @Produce json
// @Success 200 {object} dto.DataJobVacancy "Job vacancies fetched successfully"
// @Failure 400 {object} dto.Error "Invalid company ID"
// @Failure 500 {object} dto.Error "Failed to fetch job vacancies"
// @Router /api/job-vacancy/data [get]
func (h *JobVacancyManagementHandler) DataJobVacancyHandler(c *gin.Context) {
	ctx := c.Request.Context()
	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.JobVacancyManagementService.DataJobVacancy(ctx, companyID)
	if err != nil {
		log.Printf("[ERROR] GetJobVacanciesHandler - failed to fetch job vacancies: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch job vacancies",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] GetJobVacanciesHandler - fetched %d job vacancies", resp.Count)
	c.JSON(http.StatusOK, resp)
}

// DetailJobVacancyHandler godoc
// @ID DetailJobVacancyHandler
// @Security BearerToken
// @Summary Get job vacancy detail
// @Description Retrieve details of a single job vacancy by ID
// @Tags Job-Vacancy-Management
// @Param job_vacancy_id path string true "Job vacancy ID"
// @Produce json
// @Success 200 {object} dto.JobVacancyInfo "Job vacancy detail fetched successfully"
// @Failure 400 {object} dto.Error "Invalid job vacancy ID or company ID"
// @Failure 500 {object} dto.Error "Failed to fetch job vacancy detail"
// @Router /api/job-vacancy/detail/{job_vacancy_id} [get]
func (h *JobVacancyManagementHandler) DetailJobVacancyHandler(c *gin.Context) {
	ctx := c.Request.Context()
	paramJob := c.Param("job_vacancy_id")
	jobID, err := uuid.Parse(paramJob)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid job vacancy ID",
			Detail:  publicDetail(err),
		})
		return
	}
	CompanyIDStr := middleware.GetCompanyProfileID(c)
	CompanyID, err := uuid.Parse(CompanyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	job, err := h.JobVacancyManagementService.DetailJobVacancy(ctx, CompanyID, jobID)
	if err != nil {
		log.Printf("[ERROR] GetJobVacancyByIDHandler - failed to fetch job vacancy: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch job vacancy",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] GetJobVacancyByIDHandler - fetched job vacancy: %s", jobID)
	c.JSON(http.StatusOK, job)
}
