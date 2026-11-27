package handlers

import (
	"encoding/json"
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type EmployeeProfileHandler struct {
	EmployeeProfileService services.EmployeeProfileServiceInterface
}

func NewEmployeeProfileHandler(EmployeeProfileService services.EmployeeProfileServiceInterface) *EmployeeProfileHandler {
	return &EmployeeProfileHandler{
		EmployeeProfileService: EmployeeProfileService,
	}
}

// UpdateEmployeeProfileHandler godoc
// @ID UpdateEmployeeProfileHandler
// @Summary Update employee profile
// @Description Update employee personal, contact, and employment information (multipart/form-data supported)
// @Security BearerToken
// @Tags Employee-Profile
// @Accept multipart/form-data
// @Produce json
// @Param fullName formData string false "Full Name"
// @Param birthPlace formData string false "Birth Place"
// @Param birthDate formData string false "Birth Date (YYYY-MM-DD)"
// @Param gender formData string false "Gender"
// @Param ktpNumber formData string false "KTP Number"
// @Param npwpNumber formData string false "NPWP Number"
// @Param maritalStatus formData string false "Marital Status"
// @Param citizenship formData string false "Citizenship"
// @Param religion formData string false "Religion"
// @Param address formData string false "Address"
// @Param domicileAddress formData string false "Domicile Address"
// @Param bloodType formData string false "Blood Type"
// @Param phoneNumber formData string false "Phone Number"
// @Param emergencyPhone formData string false "Emergency Phone"
// @Param lastEducation formData string false "Last Education"
// @Param educationInstitute formData string false "Education Institute"
// @Param major formData string false "Major"
// @Param graduationYear formData string false "Graduation Year"
// @Param certificationJSON formData string false "Certification JSON"
// @Param spouseName formData string false "Spouse Name"
// @Param childrenJSON formData string false "Children JSON"
// @Param bpjsForHealth formData string false "BPJS for Health Number"
// @Param bpjsForWork formData string false "BPJS for Work Number"
// @Param height formData string false "Height"
// @Param weight formData string false "Weight"
// @Param diseaseHistory formData string false "Disease History"
// @Param lastMedicalCheck formData string false "Last Medical Check (YYYY-MM-DD)"
// @Param bankAccountNumber formData string false "Bank Account Number"
// @Param bankName formData string false "Bank Name"
// @Param bankAccountName formData string false "Bank Account Name"
// @Param taxStatus formData string false "Tax Status"
// @Param picture formData file false "Profile Picture"
// @Success 200 {object} dto.EmployeeDetailResponse "Employee profile updated successfully"
// @Failure 400 {object} dto.Error "Invalid request or parse form data failed"
// @Failure 500 {object} dto.Error "Failed to update employee profile"
// @Router /api/employee-profile/update [put]
func (h *EmployeeProfileHandler) UpdateEmployeeProfileHandler(c *gin.Context) {
	var req dto.UpdateEmployeeProfileRequest

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateEmployeeProfileHandler - invalid user id: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user id",
			Detail:  publicDetail(err),
		})
		return
	}
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateEmployeeProfileHandler - invalid company id: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company id",
			Detail:  publicDetail(err),
		})
		return
	}

	if err := c.Request.ParseMultipartForm(20 << 20); err != nil {

		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to parse form data",
			Detail:  publicDetail(err),
		})
		return
	}

	form := c.Request.MultipartForm

	getStr := func(key string) *string {
		if val, ok := form.Value[key]; ok && len(val) > 0 && val[0] != "" {
			v := val[0]
			return &v
		}
		return nil
	}

	var invalid []string

	getDate := func(key string) *time.Time {
		if val, ok := form.Value[key]; ok && len(val) > 0 && val[0] != "" {
			t, parseErr := time.Parse("2006-01-02", val[0])
			if parseErr != nil {
				invalid = append(invalid, key)
			} else {
				return &t
			}
		}
		return nil
	}

	req.FullName = getStr("fullName")
	req.BirthPlace = getStr("birthPlace")
	req.BirthDate = getDate("birthDate")
	req.Gender = getStr("gender")
	req.KTPNumber = getStr("ktpNumber")
	req.NPWPNumber = getStr("npwpNumber")
	req.MaritalStatus = getStr("maritalStatus")
	req.Citizenship = getStr("citizenship")
	req.Religion = getStr("religion")
	req.Address = getStr("address")
	req.DomicileAddress = getStr("domicileAddress")
	req.BloodType = getStr("bloodType")

	req.PhoneNumber = getStr("phoneNumber")
	req.EmergencyPhone = getStr("emergencyPhone")

	req.LastEducation = getStr("lastEducation")
	req.EducationInstitute = getStr("educationInstitute")
	req.Major = getStr("major")
	req.GraduationYear = getStr("graduationYear")
	req.CertificationJSON = getStr("certificationJSON")

	req.SpouseName = getStr("spouseName")
	req.ChildrenJSON = getStr("childrenJSON")

	req.BPJSForHealth = getStr("bpjsForHealth")
	req.BPJSForWork = getStr("bpjsForWork")
	req.Height = getStr("height")
	req.Weight = getStr("weight")
	req.DiseaseHistory = getStr("diseaseHistory")
	req.LastMedicalCheck = getDate("lastMedicalCheck")

	req.BankAccountNumber = getStr("bankAccountNumber")
	req.BankName = getStr("bankName")
	req.BankAccountName = getStr("bankAccountName")
	req.TaxStatus = getStr("taxStatus")

	if req.CertificationJSON != nil && json.Unmarshal([]byte(*req.CertificationJSON), &[]dto.Certification{}) != nil {
		invalid = append(invalid, "certificationJSON")
	}
	if req.ChildrenJSON != nil && json.Unmarshal([]byte(*req.ChildrenJSON), &[]dto.Children{}) != nil {
		invalid = append(invalid, "childrenJSON")
	}
	if len(invalid) > 0 {
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid value for: " + strings.Join(invalid, ", ")})
		return
	}

	_, fileHeader, _ := c.Request.FormFile("picture")
	if fileHeader != nil {
		req.Picture = fileHeader
	}

	resp, err := h.EmployeeProfileService.UpdateEmployeeProfile(userID, companyID, &req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] UpdateEmployeeProfileHandler - failed to update profile: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to update profile",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] UpdateEmployeeProfileHandler - profile updated successfully")
	c.JSON(http.StatusOK, resp)
}

// DataEmployeeProfileHandler godoc
// @ID DataEmployeeProfileHandler
// @Security BearerToken
// @Summary Get employee profile data
// @Description Retrieve detailed employee profile based on logged-in user
// @Tags Employee-Profile
// @Produce json
// @Success 200 {object} dto.EmployeeDetailResponse "Employee profile data fetched successfully"
// @Failure 400 {object} dto.Error "Invalid user ID or company profile ID"
// @Failure 404 {object} dto.Error "Employee profile not found"
// @Failure 500 {object} dto.Error "Failed to get employee profile"
// @Router /api/employee-profile/data [get]
func (h *EmployeeProfileHandler) DataEmployeeProfileHandler(c *gin.Context) {
	ctx := c.Request.Context()

	userIDStr := middleware.GetUserID(c)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] DataEmployeeProfileHandler - invalid user id: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user id",
			Detail:  publicDetail(err),
		})
		return
	}

	employeeIDStr := middleware.GetEmployeeID(c)
	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] DataEmployeeProfileHandler - invalid employee id: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee id",
			Detail:  publicDetail(err),
		})
		return
	}

	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] DataEmployeeProfileHandler - invalid company profile id: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile id",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.EmployeeProfileService.DataEmployeeProfile(ctx, userID, employeeID, companyProfileID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			log.Printf("[ERROR] GetEmployeeProfileHandler - %v", err)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "employee profile not found",
				Detail:  publicDetail(err),
			})
			return
		}

		log.Printf("[ERROR] DataEmployeeProfileHandler - %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to get employee profile",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] DataEmployeeProfileHandler - success get employee profile")
	c.JSON(http.StatusOK, resp)
}
