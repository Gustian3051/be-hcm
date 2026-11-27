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

type ApplicantManagementHandler struct {
	ApplicantManagementService services.ApplicantManagementServiceInterface
}

func NewApplicantManagementHandler(applicantManagementService services.ApplicantManagementServiceInterface) *ApplicantManagementHandler {
	return &ApplicantManagementHandler{
		ApplicantManagementService: applicantManagementService,
	}
}

// UpdateApplicantStatusHandler godoc
// @ID UpdateApplicantStatusHandler
// @Summary Update applicant status
// @Description Update the status of an applicant (e.g. approve, reject, or move to the next stage) by applicant ID.
// @Tags Applicant-Management
// @Security BearerToken
// @Accept json
// @Produce json
// @Param applicant_id path string true "Applicant ID (UUID)"
// @Param request body dto.ApprovalApplicantRequest true "Applicant status update request payload"
// @Success 200 {object} dto.ApplicantPayload "Applicant status updated successfully"
// @Failure 400 {object} dto.Error "Invalid applicant ID, request body, or user/company context"
// @Failure 401 {object} dto.Error "Unauthorized access"
// @Failure 500 {object} dto.Error "Failed to update applicant status"
// @Router /api/applicant-management/approved/{applicant_id} [put]
func (h *ApplicantManagementHandler) UpdateApplicantStatusHandler(c *gin.Context) {
	ctx := c.Request.Context()
	paramApplicant := c.Param("applicant_id")
	applicantID, err := uuid.Parse(paramApplicant)
	if err != nil {
		log.Printf("[ERROR] UpdateApplicantStatus - invalid parameter applicant ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid applicant ID",
			Detail:  publicDetail(err),
		})
		return
	}

	var req dto.ApprovalApplicantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] UpdateApplicantStatus - invalid request body: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request body",
			Detail:  publicDetail(err),
		})
		return
	}

	userID, err := uuid.Parse(middleware.GetUserID(c))
	if err != nil {
		log.Printf("[ERROR] UpdateApplicantStatus - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileID, err := uuid.Parse(middleware.GetCompanyProfileID(c))
	if err != nil {
		log.Printf("[ERROR] UpdateApplicantStatus - invalid company ID: %v", err)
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

	resp, err := h.ApplicantManagementService.UpdateApplicantStatus(ctx, applicantID, companyProfileID, userID, &req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] UpdateApplicantStatus - failed to update applicant status: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to update applicant status",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] UpdateApplicantStatus - applicant status updated successfully")
	c.JSON(http.StatusOK, resp)
}

// DataApplicantHandler godoc
// @Summary Get all applicants by company
// @ID DataApplicantHandler
// @Description Retrieve a list of all job applicants associated with the authenticated company profile.
// @Tags Applicant-Management
// @Security BearerToken
// @Accept json
// @Produce json
// @Success 200 {object} dto.DataApplicant "List of applicants retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid or missing company ID"
// @Failure 401 {object} dto.Error "Unauthorized access"
// @Failure 500 {object} dto.Error "Failed to fetch applicants"
// @Router /api/applicant-management/data [get]
func (h *ApplicantManagementHandler) DataApplicantHandler(c *gin.Context) {
	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DataApplicantHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.ApplicantManagementService.DataApplicant(c.Request.Context(), companyID)
	if err != nil {
		log.Printf("[ERROR] DataApplicantHandler - failed to fetch applicants: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch applicants",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DataApplicantHandler - fetched %d applicants", resp.Count)
	c.JSON(http.StatusOK, resp)
}

// DetailApplicantHandler godoc
// @ID DetailApplicantHandler
// @Summary Get applicant detail
// @Description Retrieve detailed information of a specific applicant belonging to the authenticated company.
// @Tags Applicant-Management
// @Security BearerToken
// @Accept json
// @Produce json
// @Param applicant_id path string true "Applicant ID (UUID)"
// @Success 200 {object} dto.ApplicantPayload "Applicant detail retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid applicant ID or company ID"
// @Failure 401 {object} dto.Error "Unauthorized access"
// @Failure 404 {object} dto.Error "Applicant not found or not part of this company"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/applicant-management/detail/{applicant_id} [get]
func (h *ApplicantManagementHandler) DetailApplicantHandler(c *gin.Context) {
	ctx := c.Request.Context()
	paramApplicant := c.Param("applicant_id")
	applicantID, err := uuid.Parse(paramApplicant)
	if err != nil {
		log.Printf("[ERROR] DetailApplicantHandler - invalid applicant ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid applicant ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DetailApplicantHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.ApplicantManagementService.DetailApplicant(ctx, companyID, applicantID)
	if err != nil {
		log.Printf("[ERROR] DetailApplicantHandler - failed to fetch applicant: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusNotFound, dto.Error{
			Message: "applicant not found or not part of this company",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DetailApplicantHandler - fetched applicant with ID: %s", applicantID)
	c.JSON(http.StatusOK, resp)
}
