package handlers

import (
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CompanyProfileHandler struct {
	CompanyProfileService services.CompanyProfileServiceInterface
}

func NewCompanyProfileHandler(companyProfileService services.CompanyProfileServiceInterface) *CompanyProfileHandler {
	return &CompanyProfileHandler{
		CompanyProfileService: companyProfileService,
	}
}

// GeneralInformationHandler godoc
// @ID GeneralInformationHandler
// @Summary Update Company General Information
// @Description Update or replace the company's profile picture (JPG, JPEG, or PNG). Requires authentication.
// @Tags Company-Profile
// @Security BearerToken
// @Accept multipart/form-data
// @Produce json
// @Param picture formData file true "Company profile picture file (PNG, JPG, JPEG)"
// @Success 200 {object} dto.CompanyProfileResponse "Company picture updated successfully"
// @Failure 400 {object} dto.Error "Invalid request parameters or file"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 404 {object} dto.Error "Company not found"
// @Failure 500 {object} dto.Error "Failed to update company picture"
// @Router /api/company-profile/update/general-information [put]
func (h *CompanyProfileHandler) GeneralInformationHandler(c *gin.Context) {
	ctx := c.Request.Context()

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] GeneralInformationHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] GeneralInformationHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	// =====================
	// TEXT FIELDS
	// =====================
	name := strings.TrimSpace(c.PostForm("name"))
	bussinessType := strings.TrimSpace(c.PostForm("bussinessType"))

	if name == "" || bussinessType == "" {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "name and bussinessType are required",
		})
		return
	}

	var coverFile *multipart.FileHeader
	var pictureFile *multipart.FileHeader

	coverFile, _ = c.FormFile("coverPicture")
	pictureFile, _ = c.FormFile("picture")

	req := &dto.GeneralInformationUpdate{
		Name:          name,
		BussinessType: bussinessType,
		CoverPicture:  coverFile,
		Picture:       pictureFile,
	}

	resp, err := h.CompanyProfileService.GeneralInformation(
		ctx,
		userID,
		companyID,
		req,
		ipAddress,
	)
	if err != nil {
		if respondKnownError(c, err) {
			return
		}
		switch {
		case strings.Contains(strings.ToLower(err.Error()), "not found"):
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "company not found",
				Detail:  publicDetail(err),
			})
		default:
			log.Printf("[ERROR] GeneralInformationHandler - failed: %v", err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to update company information",
				Detail:  publicDetail(err),
			})
		}
		return
	}

	log.Printf("[INFO] GeneralInformationHandler - success | companyID: %s", companyID)
	c.JSON(http.StatusOK, resp)
}

// CompanyInformationHandler godoc
// @ID CompanyInformationHandler
// @Summary Update Company Information
// @Description Update general company information such as name, address, contact details, and business details.
// @Tags Company-Profile
// @Security BearerToken
// @Accept json
// @Produce json
// @Param request body dto.CompanyInformationUpdate true "Company information update payload"
// @Success 200 {object} dto.CompanyProfileResponse "Company information updated successfully"
// @Failure 400 {object} dto.Error "Invalid request body or parameters"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 404 {object} dto.Error "Company not found"
// @Failure 500 {object} dto.Error "Failed to update company information"
// @Router /api/company-profile/update/information [put]
func (h *CompanyProfileHandler) CompanyInformationHandler(c *gin.Context) {
	ctx := c.Request.Context()

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateCompanyInformationHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateCompanyInformationHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	var req dto.CompanyInformationUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] UpdateCompanyInformationHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.CompanyProfileService.CompanyInformation(ctx, userID, companyID, &req, ipAddress)
	if err != nil {
		switch {
		case strings.Contains(strings.ToLower(err.Error()), "not found"):
			log.Printf("[WARN] UpdateCompanyInformationHandler - company not found: %v", err)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "company not found",
				Detail:  publicDetail(err),
			})
		default:
			log.Printf("[ERROR] UpdateCompanyInformationHandler - failed to update company information: %v", err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to update company information",
				Detail:  publicDetail(err),
			})
		}
		return
	}

	log.Printf("[INFO] UpdateCompanyInformationHandler - company information updated successfully | companyID: %s", companyID)
	c.JSON(http.StatusOK, resp)
}

// UpdateOwnerInformationHandler godoc
// @ID UpdateOwnerInformationHandler
// @Summary Update Company Owner Information
// @Description Update the owner or founder details of the authenticated company, including name, email, and contact information.
// @Tags Company-Profile
// @Security BearerToken
// @Accept json
// @Produce json
// @Param request body dto.OwnerInformationUpdate true "Owner information update payload"
// @Success 200 {object} dto.CompanyProfileResponse "Owner information updated successfully"
// @Failure 400 {object} dto.Error "Invalid request body or parameters"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 404 {object} dto.Error "Company or owner not found"
// @Failure 500 {object} dto.Error "Failed to update owner information"
// @Router /api/company-profile/update/owner [put]
func (h *CompanyProfileHandler) OwnerInformationHandler(c *gin.Context) {
	ctx := c.Request.Context()

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateOwnerInformationHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateOwnerInformationHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	var req dto.OwnerInformationUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] UpdateOwnerInformationHandler - invalid JSON body: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.CompanyProfileService.OwnerInformation(ctx, userID, companyID, &req, ipAddress)
	if err != nil {
		switch {
		case strings.Contains(strings.ToLower(err.Error()), "not found"):
			log.Printf("[WARN] UpdateOwnerInformationHandler - company or owner not found: %v", err)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "company or owner not found",
				Detail:  publicDetail(err),
			})
		default:
			log.Printf("[ERROR] UpdateOwnerInformationHandler - failed to update owner information: %v", err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to update owner information",
				Detail:  publicDetail(err),
			})
		}
		return
	}

	log.Printf("[INFO] UpdateOwnerInformationHandler - owner information updated successfully for companyID: %s", companyID)
	c.JSON(http.StatusOK, resp)
}

// DataFilesCompanyHandler godoc
// @ID DataFilesCompanyHandler
// @Summary Get All Company Documents
// @Description Retrieve all uploaded documents for the authenticated company.
// @Tags Company-Profile
// @Security BearerToken
// @Accept json
// @Produce json
// @Success 200 {object} dto.FileDocumentData "List of company documents retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid or missing company ID"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 404 {object} dto.Error "No documents found for the company"
// @Failure 500 {object} dto.Error "Failed to fetch company documents"
// @Router /api/company-profile/data/document [get]
func (h *CompanyProfileHandler) DataFilesCompanyHandler(c *gin.Context) {
	ctx := c.Request.Context()

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] DataFilesCompanyHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DataFilesCompanyHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.CompanyProfileService.DataFilesCompany(ctx, userID, companyID)
	if err != nil {
		switch {
		case strings.Contains(strings.ToLower(err.Error()), "not found"):
			log.Printf("[WARN] DataFilesCompanyHandler - no documents found for companyID: %s", companyID)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "no documents found",
				Detail:  publicDetail(err),
			})
		default:
			log.Printf("[ERROR] DataFilesCompanyHandler - failed to fetch company documents: %v", err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to fetch company documents",
				Detail:  publicDetail(err),
			})
		}
		return
	}

	log.Printf("[INFO] DataFilesCompanyHandler - successfully retrieved documents for companyID: %s", companyID)

	c.JSON(http.StatusOK, resp)
}

// UploadCompanyDocumentHandler godoc
// @ID UploadCompanyDocumentHandler
// @Summary Upload a Company Document
// @Description Upload a new document (PDF, image, etc.) for the authenticated company profile.
// @Tags Company-Profile
// @Security BearerToken
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "File to upload"
// @Param fileName formData string false "Custom file name (optional)"
// @Success 200 {object} dto.CompanyProfileResponse "Document uploaded successfully"
// @Failure 400 {object} dto.Error "Invalid company ID or missing file"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 404 {object} dto.Error "Company not found"
// @Failure 500 {object} dto.Error "Failed to upload company document"
// @Router /api/company-profile/create-document [post]
func (h *CompanyProfileHandler) UploadCompanyDocumentHandler(c *gin.Context) {
	ctx := c.Request.Context()

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] UploadCompanyDocumentHandler - invalid userID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] UploadCompanyDocumentHandler - invalid companyID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		log.Printf("[ERROR] UploadCompanyDocumentHandler - missing or invalid file: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "file is required",
			Detail:  publicDetail(err),
		})
		return
	}

	fileName := c.PostForm("fileName")
	if fileName == "" {
		fileName = file.Filename
	}

	req := &dto.FileDocument{
		FileName: fileName,
		File:     file,
	}

	resp, err := h.CompanyProfileService.UploadCompanyDocument(ctx, userID, companyID, req, ipAddress)
	if err != nil {
		if respondKnownError(c, err) {
			return
		}
		switch {
		case strings.Contains(strings.ToLower(err.Error()), "not found"):
			log.Printf("[WARN] UploadCompanyDocumentHandler - company not found | companyID: %s", companyID)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "company not found",
				Detail:  publicDetail(err),
			})
		default:
			log.Printf("[ERROR] UploadCompanyDocumentHandler - internal error | companyID: %s | Reason: %v", companyID, err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to upload company document",
				Detail:  "internal server error while uploading document",
			})
		}
		return
	}

	log.Printf("[INFO] UploadCompanyDocumentHandler - document uploaded successfully | companyID: %s | IP: %s | fileName: %s",
		companyID, ipAddress, fileName)

	c.JSON(http.StatusOK, resp)
}

// DeleteCompanyDocumentHandler godoc
// @ID DeleteCompanyDocumentHandler
// @Summary Delete a Company Document
// @Description Remove an existing company document by its file ID.
// @Tags Company-Profile
// @Security BearerToken
// @Accept json
// @Produce json
// @Param file_id path string true "File ID (UUID)"
// @Success 200 {object} dto.Success "Company document deleted successfully"
// @Failure 400 {object} dto.Error "Invalid request parameters (company ID, user ID, employee ID, or file ID)"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 404 {object} dto.Error "Company or document not found"
// @Failure 500 {object} dto.Error "Failed to delete company document"
// @Router /api/company-profile/document/{file_id} [delete]
func (h *CompanyProfileHandler) DeleteCompanyDocumentHandler(c *gin.Context) {
	ctx := c.Request.Context()
	fileIDParam := c.Param("file_id")

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteCompanyDocumentHandler - invalid userID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  publicDetail(err),
		})
		return
	}

	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteCompanyDocumentHandler - invalid companyID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  publicDetail(err),
		})
		return
	}

	fileID, err := uuid.Parse(fileIDParam)
	if err != nil {
		log.Printf("[ERROR] DeleteCompanyDocumentHandler - invalid fileID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid file ID",
			Detail:  publicDetail(err),
		})
		return
	}

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	_, err = h.CompanyProfileService.DeleteCompanyDocument(ctx, userID, companyID, fileID, ipAddress)
	if err != nil {
		switch {
		case strings.Contains(strings.ToLower(err.Error()), "not found"):
			log.Printf("[WARN] DeleteCompanyDocumentHandler - document not found | fileID: %s", fileID)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "document not found",
				Detail:  publicDetail(err),
			})
		default:
			log.Printf("[ERROR] DeleteCompanyDocumentHandler - failed to delete document | fileID: %s | Reason: %v", fileID, err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to delete company document",
				Detail:  "internal server error while deleting document",
			})
		}
		return
	}

	log.Printf("[INFO] DeleteCompanyDocumentHandler - document deleted successfully | fileID: %s | IP: %s",
		fileID, ipAddress)

	c.JSON(http.StatusOK, dto.Success{
		Message: "company document deleted successfully",
	})
}

// DataCompanyProfileHandler godoc
// @ID DataCompanyProfileHandler
// @Summary Get Company Profile Data
// @Description Retrieve detailed company profile information for the authenticated user's company.
// @Tags Company-Profile
// @Security BearerToken
// @Accept json
// @Produce json
// @Success 200 {object} dto.CompanyProfileResponse "Company profile retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid company ID"
// @Failure 401 {object} dto.Error "Unauthorized - missing or invalid credentials"
// @Failure 404 {object} dto.Error "Company profile not found"
// @Failure 500 {object} dto.Error "Failed to retrieve company profile"
// @Router /api/company-profile/data [get]
func (h *CompanyProfileHandler) DataCompanyProfileHandler(c *gin.Context) {
	ctx := c.Request.Context()

	companyIDStr := middleware.GetCompanyProfileID(c)
	if companyIDStr == "" {
		log.Printf("[WARN] DataCompanyProfileHandler - missing companyProfileID in context")
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "unauthorized",
			Detail:  "missing or invalid company profile ID",
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DataCompanyProfileHandler - invalid companyProfileID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID format",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.CompanyProfileService.DataCompanyProfile(ctx, companyID)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			log.Printf("[WARN] DataCompanyProfileHandler - company profile not found | ID: %s", companyID)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "company profile not found",
				Detail:  publicDetail(err),
			})
			return
		}

		log.Printf("[ERROR] DataCompanyProfileHandler - failed to retrieve company profile | ID: %s | Reason: %v",
			companyID, err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to retrieve company profile",
			Detail:  "an unexpected error occurred while processing your request",
		})
		return
	}

	log.Printf("[INFO] DataCompanyProfileHandler - company profile retrieved successfully | ID: %s", companyID)
	c.JSON(http.StatusOK, resp)
}
