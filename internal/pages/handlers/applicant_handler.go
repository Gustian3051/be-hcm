package handlers

import (
	"humadify/internal/dto"
	"humadify/internal/pages/services"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ApplicantHandler struct {
	ApplicantService services.ApplicantServiceInterface
}

func NewApplicantHandler(applicantService services.ApplicantServiceInterface) *ApplicantHandler {
	return &ApplicantHandler{
		ApplicantService: applicantService,
	}
}

// CreateApplicantHandler godoc
// @ID CreateApplicantHandler
// @Summary Create a new job applicant
// @Description Handle job applicant submission with required CV and certificate file uploads.
// @Tags Landing-Page
// @Accept multipart/form-data
// @Produce json
// @Param company_id path string true "Company ID (UUID)"
// @Param job_vacancy_id path string true "Job Vacancy ID (UUID)"
// @Param fullName formData string true "Full name of the applicant"
// @Param phoneNumber formData string true "Phone number of the applicant"
// @Param email formData string true "Email address of the applicant"
// @Param address formData string true "Home address of the applicant"
// @Param linkedinURL formData string false "LinkedIn profile URL"
// @Param portfolioURL formData string false "Portfolio URL"
// @Param cvFile formData file true "CV file (PDF or DOCX)"
// @Param certificateFile formData file true "Certificate file (PDF or DOCX)"
// @Success 201 {object} dto.ApplicantPayload "Applicant created successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or missing parameters"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Failed to create applicant"
// @Router /api/landing-page/create-applicant/{company_profile_id}/{job_vacancy_id} [post]
func (h *ApplicantHandler) CreateApplicantHandler(c *gin.Context) {
	var req dto.ApplicantRequest

	paramCompany := c.Param("company_profile_id")
	paramJob := c.Param("job_vacancy_id")

	if paramCompany == "" || paramJob == "" {
		log.Printf("[ERROR] CreateApplicantHandler - missing path params (company_id or job_vacancy_id)")
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "company_id and job_vacancy_id are required in the path",
		})
		return
	}

	companyID, err := uuid.Parse(paramCompany)
	if err != nil {
		log.Printf("[ERROR] CreateApplicantHandler - invalid company_id: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company_id format",
			Detail:  publicDetail(err),
		})
		return
	}

	jobVacancyID, err := uuid.Parse(paramJob)
	if err != nil {
		log.Printf("[ERROR] CreateApplicantHandler - invalid job_vacancy_id: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid job_vacancy_id format",
			Detail:  publicDetail(err),
		})
		return
	}

	if err := c.ShouldBind(&req); err != nil {
		log.Printf("[ERROR] CreateApplicantHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	if req.CVFile == nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "CV file is required",
		})
		return
	}
	if req.CertificateFile == nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "Certificate file is required",
		})
		return
	}

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	resp, err := h.ApplicantService.CreateApplicant(&req, jobVacancyID, companyID, ipAddress)
	if err != nil {
		log.Printf("[ERROR] CreateApplicantHandler - failed to create applicant: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to create applicant",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] CreateApplicantHandler - applicant created successfully: %s", resp.ID)
	c.JSON(http.StatusCreated, resp)
}

// DataJobVacancyHandler godoc
// @ID DataJobVacancyLandingPageHandler
// @Summary Get open job vacancies for landing page
// @Description Retrieve a list of currently open job vacancies to display on the landing page.
// @Tags Landing-Page
// @Accept json
// @Produce json
// @Param limit query int false "Maximum number of job vacancies to retrieve (default: 10)"
// @Success 200 {array} dto.DataJobVacancy "List of open job vacancies retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid query parameter (e.g. limit must be a positive integer)"
// @Failure 500 {object} dto.Error "Failed to fetch job vacancies"
// @Router /api/landing-page/data-job-vacancy [get]
func (h *ApplicantHandler) DataJobVacancyHandler(c *gin.Context) {
	ctx := c.Request.Context()
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid limit parameter",
			Detail:  "limit must be a positive integer",
		})
		return
	}

	limit = min(limit, 50)

	resp, err := h.ApplicantService.DataJobVacancy(ctx, limit)
	if err != nil {
		log.Printf("[ERROR] GetOpenJobVacanciesLandingPageHandler - failed: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch job vacancies",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] GetOpenJobVacanciesLandingPageHandler - fetched %d job vacancies", resp.Count)
	c.JSON(http.StatusOK, resp)
}

// DetailJobVacancyHandler godoc
// @ID DetailJobVacancyLandingPageHandler
// @Summary Get job vacancy details
// @Description Retrieve detailed information about a specific job vacancy by its ID.
// @Tags Landing-Page
// @Accept json
// @Produce json
// @Param job_vacancy_id path string true "Job Vacancy ID (UUID)"
// @Success 200 {object} dto.JobVacancyInfo "Job vacancy detail retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid job vacancy ID format"
// @Failure 404 {object} dto.Error "Job vacancy not found"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/landing-page/detail-job-vacancy/{job_vacancy_id} [get]
func (h *ApplicantHandler) DetailJobVacancyHandler(c *gin.Context) {
	ctx := c.Request.Context()
	paramJob := c.Param("job_vacancy_id")
	jobID, err := uuid.Parse(paramJob)
	if err != nil {
		log.Printf("[ERROR] DetailJobVacancyHandler - invalid parameter job vacancy ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid job vacancy ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.ApplicantService.DetailJobVacancy(ctx, jobID)
	if err != nil {
		log.Printf("[ERROR] DetailJobVacancyHandler - failed to fetch job vacancy: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusNotFound, dto.Error{
			Message: "job vacancy not found",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DetailJobVacancyHandler - fetched job vacancy: %s", resp.ID)
	c.JSON(http.StatusOK, resp)
}
