package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type EmployeeProfileServiceInterface interface {
	LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error
	DataEmployeeProfile(ctx context.Context, userID, employeeID, companyProfileID uuid.UUID) (*dto.EmployeeDetailResponse, error)
	UpdateEmployeeProfile(userID, companyProfileID uuid.UUID, req *dto.UpdateEmployeeProfileRequest, ipAddress string) (*dto.EmployeeDetailResponse, error)
}

type EmployeeProfileService struct {
	DB *gorm.DB
}

func NewEmployeeProfileService(db *gorm.DB) EmployeeProfileServiceInterface {
	return &EmployeeProfileService{
		DB: db,
	}
}

func (s *EmployeeProfileService) LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error {
	var employee models.Employee
	var employeeName string

	if err := tx.First(&employee, "user_id = ?", userID).Error; err == nil {
		employeeName = employee.FullName
	} else {
		employeeName = "New User"
	}

	logEntry := models.LogAction{
		ID:               uuid.New(),
		UserID:           &userID,
		CompanyProfileID: &companyProfileID,
		Action:           fmt.Sprintf("%s by %s", action, employeeName),
		IPAddress:        ipAddress,
		DateTime:         time.Now(),
	}

	if err := tx.Create(&logEntry).Error; err != nil {
		return fmt.Errorf("failed to create log entry: %w", err)
	}

	return nil
}

func profilePictureURL(ctx context.Context, picture *string) string {
	if picture == nil || *picture == "" {
		return ""
	}

	url, err := utils.GeneratePresignedURL(ctx, *picture, 24*time.Hour)
	if err != nil {
		return ""
	}

	return url
}

func (s *EmployeeProfileService) UpdateEmployeeProfile(userID, companyProfileID uuid.UUID, req *dto.UpdateEmployeeProfileRequest, ipAddress string) (*dto.EmployeeDetailResponse, error) {

	ctx := context.Background()
	var employee models.Employee

	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("User").
			Preload("Department").
			Preload("Role").
			Preload("Position").
			Preload("Shift").
			Preload("ShiftAssignments.Shift").
			First(&employee, "user_id = ? AND company_profile_id = ?", userID, companyProfileID).Error; err != nil {
			return fmt.Errorf("employee not found: %w", err)
		}

		if req.Picture != nil {
			objectName := fmt.Sprintf(
				"employee-profile/%s/%s",
				companyProfileID.String(),
				employee.ID.String(),
			)
			uploadRes, err := utils.UploadFileToMinio(ctx, req.Picture, objectName)
			if err != nil {
				return fmt.Errorf("failed to upload picture: %w", err)
			}
			employee.Picture = &uploadRes.ObjectName
		}

		updateString := func(dst **string, src *string) {
			if src != nil {
				value := *src
				*dst = &value
			}
		}
		updateFloat := func(dst **float64, src *float64) {
			if src != nil {
				value := *src
				*dst = &value
			}
		}
		updateTime := func(dst **time.Time, src *time.Time) {
			if src != nil {
				*dst = src
			}
		}

		if req.FullName != nil {
			employee.FullName = *req.FullName
		}
		updateString(&employee.BirthPlace, req.BirthPlace)
		updateTime(&employee.BirthDate, req.BirthDate)
		updateString(&employee.Gender, req.Gender)
		updateString(&employee.KTPNumber, req.KTPNumber)
		updateString(&employee.NPWPNumber, req.NPWPNumber)
		updateString(&employee.MaritalStatus, req.MaritalStatus)
		updateString(&employee.Citizenship, req.Citizenship)
		updateString(&employee.Religion, req.Religion)
		updateString(&employee.Address, req.Address)
		updateString(&employee.DomicileAddress, req.DomicileAddress)
		updateString(&employee.BloodType, req.BloodType)

		updateString(&employee.PhoneNumber, req.PhoneNumber)
		updateString(&employee.EmergencyPhone, req.EmergencyPhone)

		updateString(&employee.LastEducation, req.LastEducation)
		updateString(&employee.EducationInstitute, req.EducationInstitute)
		updateString(&employee.Major, req.Major)
		updateString(&employee.GraduationYear, req.GraduationYear)

		if req.CertificationJSON != nil && *req.CertificationJSON != "" {
			var certs []dto.Certification
			if err := json.Unmarshal([]byte(*req.CertificationJSON), &certs); err == nil {
				b, _ := json.Marshal(certs)
				tmp := datatypes.JSON(b)
				employee.Certification = &tmp
			}
		}

		updateString(&employee.SpouseName, req.SpouseName)
		if req.ChildrenJSON != nil && *req.ChildrenJSON != "" {
			var children []dto.Children
			if err := json.Unmarshal([]byte(*req.ChildrenJSON), &children); err == nil {
				b, _ := json.Marshal(children)
				tmp := datatypes.JSON(b)
				employee.Children = &tmp
			}
		}

		updateString(&employee.BPJSForHealth, req.BPJSForHealth)
		updateString(&employee.BPJSForWork, req.BPJSForWork)
		updateString(&employee.Height, req.Height)
		updateString(&employee.Weight, req.Weight)
		updateString(&employee.DiseaseHistory, req.DiseaseHistory)
		updateTime(&employee.LastMedicalCheck, req.LastMedicalCheck)

		updateString(&employee.BankAccountNumber, req.BankAccountNumber)
		updateString(&employee.BankName, req.BankName)
		updateString(&employee.BankAccountName, req.BankAccountName)
		updateString(&employee.TaxStatus, req.TaxStatus)
		updateFloat(&employee.BasicSalary, req.BasicSalary)
		updateFloat(&employee.Allowances, req.Allowances)
		updateFloat(&employee.TotalIncome, req.TotalIncome)

		if err := tx.Save(&employee).Error; err != nil {
			return fmt.Errorf("failed to update employee: %w", err)
		}

		if err := s.LogAction(tx, userID, companyProfileID, "Update Employee Profile", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Ambil shift aktif
	var shiftInfo *dto.ShiftInfo
	for _, empShift := range employee.ShiftAssignments {
		if empShift.IsActive && empShift.Shift != nil {
			shiftInfo = &dto.ShiftInfo{
				ID:             empShift.Shift.ID.String(),
				ShiftName:      empShift.Shift.ShiftName,
				DateStart:      helpers.DateFormat(empShift.Shift.DateStart),
				DateEnd:        helpers.DateFormat(empShift.Shift.DateEnd),
				ShiftStartTime: empShift.Shift.ShiftStartTime.Format("15:04"),
				ShiftEndTime:   empShift.Shift.ShiftEndTime.Format("15:04"),
			}
			break
		}
	}

	var dept *dto.DepartmentPayload
	if employee.Department != nil {
		dept = &dto.DepartmentPayload{
			ID:   employee.Department.ID.String(),
			Name: employee.Department.Name,
		}
	}

	var role *dto.RolePermissionPayload
	if employee.Role != nil {
		role = &dto.RolePermissionPayload{
			ID:   employee.Role.ID.String(),
			Name: employee.Role.Name,
		}
	}

	var position *dto.PositionInfo
	if employee.Position != nil {
		position = &dto.PositionInfo{
			ID:    employee.Position.ID.String(),
			Name:  employee.Position.Name,
			Level: employee.Position.Level,
		}
	}

	// Certification & Children
	var certs []dto.Certification
	if employee.Certification != nil {
		_ = json.Unmarshal([]byte(*employee.Certification), &certs)
	}
	var children []dto.Children
	if employee.Children != nil {
		_ = json.Unmarshal([]byte(*employee.Children), &children)
	}

	// Format tanggal
	birthDate := ""
	if employee.BirthDate != nil {
		birthDate = helpers.DateFormat(*employee.BirthDate)
	}
	joinedDate := ""
	if employee.JoinedDate != nil {
		joinedDate = helpers.DateFormat(*employee.JoinedDate)
	}
	resignDate := ""
	if employee.ResignDate != nil {
		resignDate = helpers.DateFormat(*employee.ResignDate)
	}
	lastMedicalCheck := ""
	if employee.LastMedicalCheck != nil {
		lastMedicalCheck = helpers.DateFormat(*employee.LastMedicalCheck)
	}

	resp := &dto.EmployeeDetailResponse{
		ID: employee.ID.String(),

		// INFORMASI PRIBADI
		Picture:         profilePictureURL(ctx, employee.Picture),
		FullName:        employee.FullName,
		Email:           employee.User.Email,
		BirthPlace:      helpers.SafeStringPtr(employee.BirthPlace),
		BirthDate:       birthDate,
		Gender:          helpers.SafeStringPtr(employee.Gender),
		KTPNumber:       helpers.SafeStringPtr(employee.KTPNumber),
		NPWPNumber:      helpers.SafeStringPtr(employee.NPWPNumber),
		MaritalStatus:   helpers.SafeStringPtr(employee.MaritalStatus),
		Citizenship:     helpers.SafeStringPtr(employee.Citizenship),
		Religion:        helpers.SafeStringPtr(employee.Religion),
		Address:         helpers.SafeStringPtr(employee.Address),
		DomicileAddress: helpers.SafeStringPtr(employee.DomicileAddress),
		BloodType:       helpers.SafeStringPtr(employee.BloodType),

		// PEKERJAAN
		IsVerified:       employee.User.IsVerified,
		IDCardNumber:     helpers.SafeStringPtr(employee.IDCardNumber),
		JoinedDate:       joinedDate,
		EmploymentStatus: employee.EmploymentStatus,
		ResignDate:       resignDate,
		Status:           employee.Status,
		Department:       helpers.DeptOrDefault(dept),
		Role:             helpers.RoleOrDefault(role),
		Position:         helpers.PositionOrDefault(position),
		Shift:            helpers.ShiftInfoOrDefault(shiftInfo),

		// KONTAK
		PhoneNumber:    helpers.SafeStringPtr(employee.PhoneNumber),
		EmergencyPhone: helpers.SafeStringPtr(employee.EmergencyPhone),

		// PENDIDIKAN
		LastEducation:      helpers.SafeStringPtr(employee.LastEducation),
		EducationInstitute: helpers.SafeStringPtr(employee.EducationInstitute),
		Major:              helpers.SafeStringPtr(employee.Major),
		GraduationYear:     helpers.SafeStringPtr(employee.GraduationYear),
		Certification:      certs,

		// KELUARGA
		SpouseName: helpers.SafeStringPtr(employee.SpouseName),
		Children:   children,

		// KESEHATAN
		BPJSForHealth:    helpers.SafeStringPtr(employee.BPJSForHealth),
		BPJSForWork:      helpers.SafeStringPtr(employee.BPJSForWork),
		Height:           helpers.SafeStringPtr(employee.Height),
		Weight:           helpers.SafeStringPtr(employee.Weight),
		DiseaseHistory:   helpers.SafeStringPtr(employee.DiseaseHistory),
		LastMedicalCheck: lastMedicalCheck,

		// KEUANGAN
		BankAccountNumber: helpers.SafeStringPtr(employee.BankAccountNumber),
		BankName:          helpers.SafeStringPtr(employee.BankName),
		BankAccountName:   helpers.SafeStringPtr(employee.BankAccountName),
		TaxStatus:         helpers.SafeStringPtr(employee.TaxStatus),
		BasicSalary:       helpers.FormatRupiah(employee.BasicSalary),
		Allowances:        helpers.FormatRupiah(employee.Allowances),
		TotalIncome:       helpers.FormatRupiah(employee.TotalIncome),
	}

	return resp, nil
}

func (s *EmployeeProfileService) DataEmployeeProfile(ctx context.Context, userID, employeeID, companyProfileID uuid.UUID) (*dto.EmployeeDetailResponse, error) {

	var emp models.Employee
	err := s.DB.WithContext(ctx).
		Preload("User").
		Preload("Department").
		Preload("Role").
		Preload("Position").
		Preload("CompanyProfile").
		Preload("ShiftAssignments.Shift").
		First(&emp, "id = ? AND company_profile_id = ?", employeeID, companyProfileID).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("employee not found")
		}
		return nil, fmt.Errorf("failed to get employee detail: %w", err)
	}

	// Ambil shift aktif
	var shiftInfo *dto.ShiftInfo
	for _, empShift := range emp.ShiftAssignments {
		if empShift.IsActive && empShift.Shift != nil {
			shiftInfo = &dto.ShiftInfo{
				ID:             empShift.Shift.ID.String(),
				ShiftName:      empShift.Shift.ShiftName,
				DateStart:      helpers.DateFormat(empShift.Shift.DateStart),
				DateEnd:        helpers.DateFormat(empShift.Shift.DateEnd),
				ShiftStartTime: empShift.Shift.ShiftStartTime.Format("15:04"),
				ShiftEndTime:   empShift.Shift.ShiftEndTime.Format("15:04"),
			}
			break
		}
	}

	var dept *dto.DepartmentPayload
	if emp.Department != nil {
		dept = &dto.DepartmentPayload{
			ID:   emp.Department.ID.String(),
			Name: emp.Department.Name,
		}
	}

	var role *dto.RolePermissionPayload
	if emp.Role != nil {
		role = &dto.RolePermissionPayload{
			ID:   emp.Role.ID.String(),
			Name: emp.Role.Name,
		}
	}

	var position *dto.PositionInfo
	if emp.Position != nil {
		position = &dto.PositionInfo{
			ID:    emp.Position.ID.String(),
			Name:  emp.Position.Name,
			Level: emp.Position.Level,
		}
	}

	// Certification & Children
	var certs []dto.Certification
	if emp.Certification != nil {
		_ = json.Unmarshal([]byte(*emp.Certification), &certs)
	}
	var children []dto.Children
	if emp.Children != nil {
		_ = json.Unmarshal([]byte(*emp.Children), &children)
	}

	// Format tanggal
	birthDate := ""
	if emp.BirthDate != nil {
		birthDate = helpers.DateFormat(*emp.BirthDate)
	}
	joinedDate := ""
	if emp.JoinedDate != nil {
		joinedDate = helpers.DateFormat(*emp.JoinedDate)
	}
	resignDate := ""
	if emp.ResignDate != nil {
		resignDate = helpers.DateFormat(*emp.ResignDate)
	}
	lastMedicalCheck := ""
	if emp.LastMedicalCheck != nil {
		lastMedicalCheck = helpers.DateFormat(*emp.LastMedicalCheck)
	}

	resp := dto.EmployeeDetailResponse{
		ID: emp.ID.String(),

		// INFORMASI PRIBADI
		Picture:         profilePictureURL(ctx, emp.Picture),
		FullName:        emp.FullName,
		Email:           emp.User.Email,
		BirthPlace:      helpers.SafeStringPtr(emp.BirthPlace),
		BirthDate:       birthDate,
		Gender:          helpers.SafeStringPtr(emp.Gender),
		KTPNumber:       helpers.SafeStringPtr(emp.KTPNumber),
		NPWPNumber:      helpers.SafeStringPtr(emp.NPWPNumber),
		MaritalStatus:   helpers.SafeStringPtr(emp.MaritalStatus),
		Citizenship:     helpers.SafeStringPtr(emp.Citizenship),
		Religion:        helpers.SafeStringPtr(emp.Religion),
		Address:         helpers.SafeStringPtr(emp.Address),
		DomicileAddress: helpers.SafeStringPtr(emp.DomicileAddress),
		BloodType:       helpers.SafeStringPtr(emp.BloodType),

		// PEKERJAAN
		IsVerified:       emp.User.IsVerified,
		IDCardNumber:     helpers.SafeStringPtr(emp.IDCardNumber),
		JoinedDate:       joinedDate,
		EmploymentStatus: emp.EmploymentStatus,
		ResignDate:       resignDate,
		Status:           emp.Status,
		Department:       helpers.DeptOrDefault(dept),
		Role:             helpers.RoleOrDefault(role),
		Position:         helpers.PositionOrDefault(position),
		Shift:            helpers.ShiftInfoOrDefault(shiftInfo),

		// KONTAK
		PhoneNumber:    helpers.SafeStringPtr(emp.PhoneNumber),
		EmergencyPhone: helpers.SafeStringPtr(emp.EmergencyPhone),

		// PENDIDIKAN
		LastEducation:      helpers.SafeStringPtr(emp.LastEducation),
		EducationInstitute: helpers.SafeStringPtr(emp.EducationInstitute),
		Major:              helpers.SafeStringPtr(emp.Major),
		GraduationYear:     helpers.SafeStringPtr(emp.GraduationYear),
		Certification:      certs,

		// KELUARGA
		SpouseName: helpers.SafeStringPtr(emp.SpouseName),
		Children:   children,

		// KESEHATAN
		BPJSForHealth:    helpers.SafeStringPtr(emp.BPJSForHealth),
		BPJSForWork:      helpers.SafeStringPtr(emp.BPJSForWork),
		Height:           helpers.SafeStringPtr(emp.Height),
		Weight:           helpers.SafeStringPtr(emp.Weight),
		DiseaseHistory:   helpers.SafeStringPtr(emp.DiseaseHistory),
		LastMedicalCheck: lastMedicalCheck,

		// KEUANGAN
		BankAccountNumber: helpers.SafeStringPtr(emp.BankAccountNumber),
		BankName:          helpers.SafeStringPtr(emp.BankName),
		BankAccountName:   helpers.SafeStringPtr(emp.BankAccountName),
		TaxStatus:         helpers.SafeStringPtr(emp.TaxStatus),
		BasicSalary:       helpers.FormatRupiah(emp.BasicSalary),
		Allowances:        helpers.FormatRupiah(emp.Allowances),
		TotalIncome:       helpers.FormatRupiah(emp.TotalIncome),
	}

	return &resp, nil
}
