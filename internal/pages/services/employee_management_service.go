package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime/multipart"
	"reflect"
	"strings"
	"time"

	"humadify/database"
	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type EmployeeManagementServiceInterface interface {
	CreateEmployee(userID, companyProfileID uuid.UUID, req dto.EmployeeRequest, ipAddress string) (*dto.EmployeePayload, error)
	UpdateEmployee(userID, employeeID, companyProfileID uuid.UUID, req dto.EmployeeRequest, ipAddress string) (*dto.EmployeePayload, error)
	DeleteEmployee(userID, employeeID, companyProfileID uuid.UUID, ipAddress string) error

	DataEmployee(ctx context.Context, userID, companyProfileID uuid.UUID) (*dto.DataEmployee, error)
	DetailEmployee(ctx context.Context, userID, companyProfileID uuid.UUID) (*dto.EmployeeDetailResponse, error)

	GenerateEmployeeTemplate(userID, companyProfileID uuid.UUID, ipAddress string) (*bytes.Buffer, error)
	ImportEmployees(userID, companyProfileID uuid.UUID, ipAddress string, file multipart.File) (*dto.ImportResult, error)
	ExportEmployees(ctx context.Context, companyProfileID uuid.UUID) (*bytes.Buffer, error)
}

type EmployeeManagementService struct {
	DB       *gorm.DB
	Enforcer *casbin.SyncedEnforcer
}

func NewEmployeeManagementService(db *gorm.DB, enforcer *casbin.SyncedEnforcer) EmployeeManagementServiceInterface {
	return &EmployeeManagementService{
		DB:       db,
		Enforcer: enforcer,
	}
}

func (s *EmployeeManagementService) CreateEmployee(userID, companyProfileID uuid.UUID, req dto.EmployeeRequest, ipAddress string) (*dto.EmployeePayload, error) {
	resp, err := s.createEmployee(userID, companyProfileID, req, ipAddress)
	if err != nil {
		return nil, err
	}
	syncPolicies(s.DB, s.Enforcer, companyProfileID)
	return resp, nil
}

func (s *EmployeeManagementService) createEmployee(userID, companyProfileID uuid.UUID, req dto.EmployeeRequest, ipAddress string) (*dto.EmployeePayload, error) {
	req.Email = normalizeEmail(req.Email)
	var (
		emailToSend   string
		emailBody     string
		needSendEmail bool
		resp          *dto.EmployeePayload
	)

	ctx := context.Background()

	req.FullName = helpers.ToTitleCase(req.FullName)
	if req.EmploymentStatus != "" {
		req.EmploymentStatus = helpers.ToTitleCase(req.EmploymentStatus)
	}

	if strings.TrimSpace(req.FullName) == "" || strings.TrimSpace(req.Email) == "" || strings.TrimSpace(req.DepartmentID) == "" || strings.TrimSpace(req.RoleID) == "" || strings.TrimSpace(req.PositionID) == "" {
		return nil, fmt.Errorf("missing required fields")
	}

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var companyProfile models.CompanyProfile
		if err := tx.WithContext(ctx).First(&companyProfile, "id = ?", companyProfileID).Error; err != nil {
			return fmt.Errorf("company profile not found: %w", err)
		}

		roleID, _ := uuid.Parse(req.RoleID)
		positionID, _ := uuid.Parse(req.PositionID)
		deptID, _ := uuid.Parse(req.DepartmentID)

		var role models.Role
		if err := tx.First(&role, "id = ? AND company_profile_id = ?", roleID, companyProfileID).Error; err != nil {
			return fmt.Errorf("role not found: %w", err)
		}
		if err := requireGrantsForRole(tx, userID, companyProfileID, role.ID); err != nil {
			return err
		}

		var position models.Position
		if err := tx.First(&position, "id = ? AND company_profile_id = ?", positionID, companyProfileID).Error; err != nil {
			return fmt.Errorf("position not found: %w", err)
		}

		var department models.Department
		if err := tx.First(&department, "id = ? AND company_profile_id = ?", deptID, companyProfileID).Error; err != nil {
			return fmt.Errorf("department not found: %w", err)
		}

		// Cek user exist
		var existingUser models.User
		if err := tx.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
			return fmt.Errorf("user with email %s already exists", req.Email)
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to query user: %w", err)
		}

		// Generate password
		password, err := utils.GeneratePassword(10)
		if err != nil {
			return fmt.Errorf("failed generate password: %w", err)
		}
		passwordHash, err := utils.HashPassword(password)
		if err != nil {
			return fmt.Errorf("failed hash generated password: %w", err)
		}
		user := &models.User{
			ID:               uuid.New(),
			Email:            strings.ToLower(strings.TrimSpace(req.Email)),
			Password:         passwordHash,
			IsVerified:       req.IsVerified != nil && *req.IsVerified,
			NeedsProfile:     false,
			CompanyProfileID: &companyProfileID,
			CreatedAt:        time.Now(),
		}
		if err := tx.Create(user).Error; err != nil {
			return fmt.Errorf("failed to create user: %w", err)
		}

		emailToSend = req.Email
		emailBody = utils.GenerateEmployeeEmail(req.FullName, req.Email, password)
		needSendEmail = true

		var joinedDate *time.Time
		if !req.JoinedDate.IsZero() {
			joinedDate = &req.JoinedDate
		}

		status := "active"
		if req.Status != "" {
			status = req.Status
		}

		employee := &models.Employee{
			ID:               uuid.New(),
			UserID:           user.ID,
			CompanyProfileID: companyProfileID,
			IDCardNumber:     req.IDCardNumber,
			FullName:         req.FullName,
			DepartmentID:     &deptID,
			PositionID:       &positionID,
			RoleID:           role.ID,
			EmploymentStatus: req.EmploymentStatus,
			JoinedDate:       joinedDate,
			Status:           status,
			CreatedAt:        time.Now(),
		}
		if err := tx.Create(employee).Error; err != nil {
			return fmt.Errorf("failed to create employee: %w", err)
		}

		if err := utils.CreateLeaveTicket(tx, companyProfileID, employee.ID, utils.DefaultLeaveQuota); err != nil {
			return err
		}

		joined := ""
		if employee.JoinedDate != nil {
			joined = employee.JoinedDate.Format("2006-01-02")
		}

		resp = &dto.EmployeePayload{
			ID:               employee.ID.String(),
			DepartmentID:     deptID.String(),
			PositionID:       positionID.String(),
			RoleID:           role.ID.String(),
			Email:            user.Email,
			IsVerified:       user.IsVerified,
			IDCardNumber:     helpers.SafeStringPtr(employee.IDCardNumber),
			FullName:         employee.FullName,
			DepartmentName:   department.Name,
			PositionName:     position.Name,
			RoleName:         role.Name,
			EmploymentStatus: employee.EmploymentStatus,
			JoinedDate:       joined,
			Status:           employee.Status,
		}

		action := fmt.Sprintf("Membuat data karyawan baru dengan nama '%s'", req.FullName)
		return utils.LogAction(tx, userID, companyProfileID, action, ipAddress)
	})

	if err != nil {
		return nil, err
	}

	if needSendEmail {
		go func() {
			if err := utils.SendEmail(emailToSend, "Akun Anda berhasil dibuat", emailBody); err != nil {
				log.Printf("[WARN] Failed to send email to %s: %v", emailToSend, err)
			}
		}()
	}

	return resp, nil
}

func (s *EmployeeManagementService) UpdateEmployee(userID, employeeID, companyProfileID uuid.UUID, req dto.EmployeeRequest, ipAddress string) (*dto.EmployeePayload, error) {
	req.Email = normalizeEmail(req.Email)
	var resp *dto.EmployeePayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		// Ambil employee + relasi lengkap
		var employee models.Employee
		if err := tx.
			Preload("User").
			Preload("Department").
			Preload("Role").
			Preload("Position").
			Preload("Shift").
			Where("id = ? AND company_profile_id = ?", employeeID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found: %w", err)
		}

		if employee.User == nil {
			return fmt.Errorf("associated user not found for employee")
		}

		// Nobody may change an account that holds more access than their own.
		currentRole, currentPermissions, err := roleWithPermissions(tx, employee.RoleID, companyProfileID)
		if err != nil {
			return err
		}
		if err := requireGrants(tx, userID, companyProfileID, currentPermissions); err != nil {
			return err
		}

		// Update Email
		if req.Email != "" && req.Email != employee.User.Email {
			var existingUser models.User
			if err := tx.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
				if existingUser.ID != employee.UserID {
					return fmt.Errorf("email %s already in use", req.Email)
				}
			}

			if err := tx.Model(&employee.User).Update("email", req.Email).Error; err != nil {
				return fmt.Errorf("failed update email: %w", err)
			}
			employee.User.Email = req.Email
		}

		// Update IsVerified
		if req.IsVerified != nil {
			if err := tx.Model(&employee.User).Update("is_verified", *req.IsVerified).Error; err != nil {
				return fmt.Errorf("failed update verification: %w", err)
			}
			employee.User.IsVerified = *req.IsVerified
		}

		// Update Department
		var department *models.Department
		if req.DepartmentID != "" {
			deptID, err := uuid.Parse(req.DepartmentID)
			if err != nil {
				return fmt.Errorf("invalid departmentId")
			}
			var dept models.Department
			if err := tx.First(&dept, "id = ? AND company_profile_id = ?", deptID, companyProfileID).Error; err != nil {
				return fmt.Errorf("department not found")
			}
			employee.DepartmentID = &deptID
			department = &dept
		} else {
			department = employee.Department
		}

		// Update Role
		var role *models.Role
		if req.RoleID != "" {
			roleID, err := uuid.Parse(req.RoleID)
			if err != nil {
				return fmt.Errorf("invalid roleId")
			}
			var rl models.Role
			if err := tx.First(&rl, "id = ? AND company_profile_id = ?", roleID, companyProfileID).Error; err != nil {
				return fmt.Errorf("role not found")
			}
			if roleID != employee.RoleID {
				if err := requireGrantsForRole(tx, userID, companyProfileID, roleID); err != nil {
					return err
				}
				if isAdminRoleName(currentRole.Name) {
					if err := requireAnotherAdmin(tx, companyProfileID, currentRole.ID, employee.ID); err != nil {
						return err
					}
				}
			}
			employee.RoleID = roleID
			role = &rl
		} else {
			role = employee.Role
		}

		// Update Position
		var position *models.Position
		if req.PositionID != "" {
			posID, err := uuid.Parse(req.PositionID)
			if err != nil {
				return fmt.Errorf("invalid positionId")
			}
			var pos models.Position
			if err := tx.First(&pos, "id = ? AND company_profile_id = ?", posID, companyProfileID).Error; err != nil {
				return fmt.Errorf("position not found")
			}
			employee.PositionID = &posID
			position = &pos
		} else {
			position = employee.Position
		}

		// Update other fields
		if req.IDCardNumber != nil {
			employee.IDCardNumber = req.IDCardNumber
		}
		if req.FullName != "" {
			employee.FullName = helpers.ToTitleCase(req.FullName)
		}
		if req.EmploymentStatus != "" {
			employee.EmploymentStatus = helpers.ToTitleCase(req.EmploymentStatus)
		}
		if req.Status != "" {
			employee.Status = req.Status
		}
		if !req.JoinedDate.IsZero() {
			employee.JoinedDate = &req.JoinedDate
		}

		employee.UpdatedAt = time.Now()
		if err := tx.Omit(clause.Associations).Save(&employee).Error; err != nil {
			return fmt.Errorf("failed to update employee: %w", err)
		}

		// Ambil company
		var company models.CompanyProfile
		if err := tx.First(&company, "id = ?", companyProfileID).Error; err != nil {
			return fmt.Errorf("failed to load company profile")
		}

		joined := ""
		if employee.JoinedDate != nil {
			joined = employee.JoinedDate.Format("2006-01-02")
		}

		deptName := ""
		if department != nil {
			deptName = department.Name
		}

		roleName := ""
		if role != nil {
			roleName = role.Name
		}

		positionName := ""
		if position != nil {
			positionName = position.Name
		}

		departmentID := ""
		if employee.DepartmentID != nil {
			departmentID = employee.DepartmentID.String()
		}
		positionID := ""
		if employee.PositionID != nil {
			positionID = employee.PositionID.String()
		}

		resp = &dto.EmployeePayload{
			ID:               employee.ID.String(),
			DepartmentID:     departmentID,
			PositionID:       positionID,
			RoleID:           employee.RoleID.String(),
			Email:            employee.User.Email,
			IsVerified:       employee.User.IsVerified,
			IDCardNumber:     helpers.SafeStringPtr(employee.IDCardNumber),
			FullName:         employee.FullName,
			DepartmentName:   deptName,
			RoleName:         roleName,
			PositionName:     positionName,
			EmploymentStatus: employee.EmploymentStatus,
			JoinedDate:       joined,
			Status:           employee.Status,
		}

		return utils.LogAction(tx, userID, companyProfileID,
			fmt.Sprintf("Edit Pegawai '%s'", employee.FullName), ipAddress)
	})

	if err != nil {
		return nil, err
	}

	syncPolicies(s.DB, s.Enforcer, companyProfileID)

	return resp, nil
}

func (s *EmployeeManagementService) DeleteEmployee(userID, employeeID, companyProfileID uuid.UUID, ipAddress string) error {
	ctx := context.Background()

	var deletedUserID uuid.UUID
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		// 1. Cek apakah employee ada
		var employee models.Employee
		if err := tx.WithContext(ctx).
			Preload("User").
			First(&employee, "id = ? AND company_profile_id = ?", employeeID, companyProfileID).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("employee not found")
			}
			return fmt.Errorf("failed to fetch employee: %w", err)
		}

		role, permissions, err := roleWithPermissions(tx, employee.RoleID, companyProfileID)
		if err != nil {
			return err
		}
		if err := requireGrants(tx, userID, companyProfileID, permissions); err != nil {
			return err
		}
		if isAdminRoleName(role.Name) {
			if err := requireAnotherAdmin(tx, companyProfileID, role.ID, employee.ID); err != nil {
				return err
			}
		}
		deletedUserID = employee.UserID

		if err := handOverWork(tx, userID, companyProfileID, employee.ID); err != nil {
			return err
		}

		// 2. Hapus data terkait terlebih dahulu (CASCADE manual)
		// Hapus shift assignments
		if err := tx.Where("employee_id = ?", employeeID).Delete(&models.ShiftAssignment{}).Error; err != nil {
			return fmt.Errorf("failed to delete shift assignments: %w", err)
		}

		// Hapus attendance records jika ada
		if err := tx.Where("employee_id = ?", employeeID).Delete(&models.Attendance{}).Error; err != nil {
			return fmt.Errorf("failed to delete attendance records: %w", err)
		}

		// Hapus leave requests jika ada
		if err := tx.Where("employee_id = ?", employeeID).Delete(&models.WorkLeave{}).Error; err != nil {
			return fmt.Errorf("failed to delete leave requests: %w", err)
		}

		// After the leave requests, which reference the balance.
		if err := tx.Where("employee_id = ?", employeeID).Delete(&models.LeaveBalance{}).Error; err != nil {
			return fmt.Errorf("failed to delete leave balances: %w", err)
		}

		// 3. Hapus employee
		if err := tx.Delete(&employee).Error; err != nil {
			return fmt.Errorf("failed to delete employee: %w", err)
		}

		// 4. Cek dan hapus user jika tidak ada employee lain yang menggunakan
		var associatedUserID uuid.UUID
		if employee.User != nil {
			associatedUserID = employee.User.ID
		}

		if associatedUserID != uuid.Nil {
			var count int64
			if err := tx.Model(&models.Employee{}).
				Where("user_id = ?", associatedUserID).
				Count(&count).Error; err != nil {
				return fmt.Errorf("failed to check other employee records: %w", err)
			}

			if count == 0 {
				if err := tx.Delete(&models.User{}, "id = ?", associatedUserID).Error; err != nil {
					return fmt.Errorf("failed to delete associated user: %w", err)
				}
			}
		}

		// 5. Log action
		action := fmt.Sprintf("Menghapus pegawai '%s'", employee.FullName)
		if err := utils.LogAction(tx, userID, companyProfileID, action, ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	syncPolicies(s.DB, s.Enforcer, companyProfileID)
	s.endSessions(ctx, deletedUserID)
	return nil
}

func (s *EmployeeManagementService) DataEmployee(ctx context.Context, userID, companyProfileID uuid.UUID) (*dto.DataEmployee, error) {

	var employees []models.Employee

	err := s.DB.WithContext(ctx).
		Preload("User").
		Preload("Department").
		Preload("Role").
		Preload("Position").
		Preload("CompanyProfile").
		Preload("ShiftAssignments.Shift").
		Where("company_profile_id = ?", companyProfileID).
		Scopes(utils.Paginate(ctx)).
		Find(&employees).Error

	if err != nil {
		return nil, fmt.Errorf("failed to get employees: %w", err)
	}

	var total int64
	if err := s.DB.WithContext(ctx).Model(&models.Employee{}).Where("company_profile_id = ?", companyProfileID).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count employees: %w", err)
	}

	responses := make([]dto.EmployeePayload, 0, len(employees))

	for _, emp := range employees {

		deptName := ""
		if emp.Department != nil {
			deptName = emp.Department.Name
		}

		roleName := ""
		if emp.Role != nil {
			roleName = emp.Role.Name
		}

		positionName := ""
		if emp.Position != nil {
			positionName = emp.Position.Name
		}

		email := ""
		isVerified := false
		if emp.User != nil {
			email = emp.User.Email
			isVerified = emp.User.IsVerified
		}

		idCard := ""
		if emp.IDCardNumber != nil {
			idCard = *emp.IDCardNumber
		}

		joinedDate := ""
		if emp.JoinedDate != nil {
			joinedDate = emp.JoinedDate.Format("2006-01-02")
		}

		departmentID := ""
		if emp.DepartmentID != nil {
			departmentID = emp.DepartmentID.String()
		}
		positionID := ""
		if emp.PositionID != nil {
			positionID = emp.PositionID.String()
		}

		payload := dto.EmployeePayload{
			ID:               emp.ID.String(),
			DepartmentID:     departmentID,
			PositionID:       positionID,
			RoleID:           emp.RoleID.String(),
			Email:            email,
			IsVerified:       isVerified,
			IDCardNumber:     idCard,
			FullName:         emp.FullName,
			DepartmentName:   deptName,
			PositionName:     positionName,
			RoleName:         roleName,
			EmploymentStatus: emp.EmploymentStatus,
			JoinedDate:       joinedDate,
			Status:           emp.Status,
		}

		responses = append(responses, payload)
	}

	return &dto.DataEmployee{
		Count: int(total),
		Data:  responses,
	}, nil
}

func (s *EmployeeManagementService) DetailEmployee(ctx context.Context, employeeID, companyProfileID uuid.UUID) (*dto.EmployeeDetailResponse, error) {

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

	if emp.User == nil {
		emp.User = &models.User{}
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
		Picture:         helpers.SafeStringPtr(emp.Picture),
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

func (s *EmployeeManagementService) GenerateEmployeeTemplate(userID, companyProfileID uuid.UUID, ipAddress string) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheet := "EmployeeTemplate"

	illegalChars := []rune{':', '\\', '/', '?', '*', '[', ']'}
	for _, ch := range illegalChars {
		if strings.ContainsRune(sheet, ch) {
			return nil, fmt.Errorf("invalid sheet name: contains illegal character '%c'", ch)
		}
	}

	index, err := f.NewSheet(sheet)
	if err != nil {
		return nil, fmt.Errorf("failed to create new sheet: %w", err)
	}
	f.SetActiveSheet(index)

	if f.GetSheetName(0) == "Sheet1" {
		if err := f.DeleteSheet("Sheet1"); err != nil {
			fmt.Printf("[WARN] failed to delete Sheet1: %v\n", err)
		}
	}

	var (
		departments []models.Department
		positions   []models.Position
		roles       []models.Role
		employee    models.Employee
	)

	if err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("company_profile_id = ?", companyProfileID).Find(&departments).Error; err != nil {
			return fmt.Errorf("failed to load departments: %w", err)
		}
		if err := tx.Where("company_profile_id = ?", companyProfileID).Find(&roles).Error; err != nil {
			return fmt.Errorf("failed to load roles: %w", err)
		}
		if err := tx.Where("company_profile_id = ?", companyProfileID).Find(&positions).Error; err != nil {
			return fmt.Errorf("failed to load positions: %w", err)
		}

		if err := tx.First(&employee, "id = ? AND company_profile_id = ?", userID, companyProfileID).Error; err != nil {
			employee.FullName = "Unknown"
		}

		if err := utils.LogAction(tx, userID, companyProfileID, "Downloaded employee template", ipAddress); err != nil {
			fmt.Printf("[WARN] failed to log action: %v\n", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	headers := []string{
		"Email",
		"IDCardNumber",
		"FullName",
		"DepartmentName",
		"PositionName",
		"RoleName",
		"EmploymentStatus",
		"JoinedDate (dd/mm/yyyy)",
	}

	for i, h := range headers {
		col := string(rune('A' + i))
		cell := col + "1"
		_ = f.SetCellValue(sheet, cell, h)
		style, _ := f.NewStyle(&excelize.Style{
			Font: &excelize.Font{Bold: true},
			Fill: excelize.Fill{
				Type:    "pattern",
				Color:   []string{"#DCE6F1"},
				Pattern: 1,
			},
			Alignment: &excelize.Alignment{Horizontal: "center"},
		})
		_ = f.SetCellStyle(sheet, cell, cell, style)
	}

	example := []interface{}{
		"example@email.com",
		"EMP-0123",
		"John Doe",
		"Human Resource",
		"HR Officer",
		"Staff",
		"Tetap",
		time.Now().Format("02/01/2006"),
	}
	for i, v := range example {
		col := string(rune('A' + i))
		_ = f.SetCellValue(sheet, col+"2", v)
	}

	for i := range headers {
		col := string(rune('A' + i))
		_ = f.SetColWidth(sheet, col, col, 25)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}

	return &buf, nil
}

func (s *EmployeeManagementService) ImportEmployees(userID, companyProfileID uuid.UUID, ipAddress string, file multipart.File) (*dto.ImportResult, error) {

	f, err := excelize.OpenReader(file, excelize.Options{UnzipSizeLimit: 50 << 20, UnzipXMLSizeLimit: 20 << 20})
	if err != nil {
		return nil, fmt.Errorf("failed to read Excel file: %w", err)
	}
	defer f.Close()

	sheet := "EmployeeTemplate"
	if !s.sheetExists(f, sheet) {
		sheets := f.GetSheetList()
		if len(sheets) == 0 {
			return nil, fmt.Errorf("no sheets found in Excel file")
		}
		sheet = sheets[0]
	}

	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, fmt.Errorf("failed to read rows: %w", err)
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("no data found in Excel file")
	}

	if len(rows)-1 > MaxImportRows {
		return nil, invalidInput("at most %d rows can be imported at once", MaxImportRows)
	}

	var (
		successList []dto.EmployeePayload
		failedRows  []string
	)

	ctx := context.Background()

	// ============================================================
	// 🔥 LOAD DEPARTMENTS TANPA REPOSITORY
	// ============================================================
	var departments []models.Department
	if err := s.DB.WithContext(ctx).
		Where("company_profile_id = ?", companyProfileID).
		Find(&departments).Error; err != nil {
		return nil, fmt.Errorf("failed to load departments: %w", err)
	}

	var roles []models.Role
	if err := s.DB.WithContext(ctx).
		Where("company_profile_id = ?", companyProfileID).
		Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("failed to load roles: %w", err)
	}

	var positions []models.Position
	if err := s.DB.WithContext(ctx).
		Where("company_profile_id = ?", companyProfileID).
		Find(&positions).Error; err != nil {
		return nil, fmt.Errorf("failed to load positions: %w", err)
	}

	// Mapping
	deptMap := map[string]uuid.UUID{}
	for _, d := range departments {
		deptMap[strings.ToLower(strings.TrimSpace(d.Name))] = d.ID
	}

	roleMap := map[string]uuid.UUID{}
	for _, r := range roles {
		roleMap[strings.ToLower(strings.TrimSpace(r.Name))] = r.ID
	}

	positionMap := map[string]uuid.UUID{}
	for _, position := range positions {
		positionMap[strings.ToLower(strings.TrimSpace(position.Name))] = position.ID
	}

	// ============================================================
	// 🔥 PROCESS EACH ROW
	// ============================================================
	for i, row := range rows[1:] {

		for len(row) < 8 {
			row = append(row, "")
		}

		email := strings.TrimSpace(row[0])
		idCard := strings.TrimSpace(row[1])
		fullName := strings.TrimSpace(row[2])
		deptName := strings.ToLower(strings.TrimSpace(row[3]))
		positionName := strings.ToLower(strings.TrimSpace(row[4]))
		roleName := strings.ToLower(strings.TrimSpace(row[5]))
		employmentStatus := strings.TrimSpace(row[6])
		rawDate := strings.TrimSpace(row[7])

		if email == "" || fullName == "" {
			failedRows = append(failedRows, fmt.Sprintf("Row %d: email or full name empty", i+2))
			continue
		}

		deptID, ok := deptMap[deptName]
		if !ok {
			failedRows = append(failedRows,
				fmt.Sprintf("Row %d: unknown department '%s'", i+2, row[3]))
			continue
		}

		positionID, ok := positionMap[positionName]
		if !ok {
			failedRows = append(failedRows,
				fmt.Sprintf("Row %d: unknown position '%s'", i+2, row[4]))
			continue
		}

		roleID, ok := roleMap[roleName]
		if !ok {
			failedRows = append(failedRows,
				fmt.Sprintf("Row %d: unknown role '%s'", i+2, row[5]))
			continue
		}

		// Parse Tanggal
		var joined time.Time
		if rawDate != "" {
			parsed, err := helpers.ParseExcelDateToTime(rawDate)
			if err != nil {
				failedRows = append(failedRows,
					fmt.Sprintf("Row %d: invalid date '%s'", i+2, rawDate))
				continue
			}
			joined = parsed
		}

		// Build payload → langsung pakai CreateEmployee
		req := dto.EmployeeRequest{
			Email:            email,
			IDCardNumber:     &idCard,
			FullName:         fullName,
			DepartmentID:     deptID.String(),
			PositionID:       positionID.String(),
			RoleID:           roleID.String(),
			EmploymentStatus: employmentStatus,
			JoinedDate:       joined,
		}

		resp, err := s.createEmployee(userID, companyProfileID, req, ipAddress)
		if err != nil {
			failedRows = append(failedRows,
				fmt.Sprintf("Row %d failed: %v", i+2, err))
			continue
		}

		successList = append(successList, *resp)
	}

	syncPolicies(s.DB, s.Enforcer, companyProfileID)

	// Log
	_ = utils.LogAction(
		s.DB,
		userID,
		companyProfileID,
		fmt.Sprintf("Imported %d employees, failed %d", len(successList), len(failedRows)),
		ipAddress,
	)

	return &dto.ImportResult{Count: len(successList), Data: successList, Errors: failedRows}, nil
}

// func (s *EmployeeManagementService) ImportEmployees(userID, companyProfileID uuid.UUID, ipAddress string, file multipart.File) ([]dto.EmployeePayload, error) {
// 	f, err := excelize.OpenReader(file)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to read Excel file: %w", err)
// 	}
// 	defer f.Close()

// 	sheet := "EmployeeTemplate"
// 	if !s.sheetExists(f, sheet) {
// 		sheetList := f.GetSheetList()
// 		if len(sheetList) == 0 {
// 			return nil, fmt.Errorf("no sheets found in Excel file")
// 		}
// 		sheet = sheetList[0]
// 		log.Printf("[INFO] Using sheet: %s", sheet)
// 	}

// 	rows, err := f.GetRows(sheet)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to read rows from sheet: %w", err)
// 	}
// 	if len(rows) < 2 {
// 		return nil, fmt.Errorf("no data found in Excel file")
// 	}

// 	var (
// 		successList []dto.EmployeePayload
// 		failedRows  []string
// 	)

// 	// === LOAD DEPARTMENTS ===
// 	var departments []models.Department
// 	if err := s.DB.Where("company_profile_id = ?", companyProfileID).Find(&departments).Error; err != nil {
// 		return nil, fmt.Errorf("failed to load departments: %w", err)
// 	}

// 	// === LOAD ROLES ===
// 	var roles []models.Role
// 	if err := s.DB.Where("company_profile_id = ?", companyProfileID).Find(&roles).Error; err != nil {
// 		return nil, fmt.Errorf("failed to load roles: %w", err)
// 	}

// 	// === MAP NAME → ID ===
// 	deptMap := make(map[string]uuid.UUID)
// 	for _, d := range departments {
// 		deptMap[strings.ToLower(strings.TrimSpace(d.Name))] = d.ID
// 	}

// 	roleMap := make(map[string]uuid.UUID)
// 	for _, r := range roles {
// 		roleMap[strings.ToLower(strings.TrimSpace(r.Name))] = r.ID
// 	}

// 	// === PROCESS ROWS ===
// 	for i, row := range rows[1:] {
// 		if len(row) < 7 {
// 			failedRows = append(failedRows, fmt.Sprintf("Row %d: incomplete data", i+2))
// 			continue
// 		}

// 		email := strings.TrimSpace(row[0])
// 		idCard := strings.TrimSpace(row[1])
// 		fullName := strings.TrimSpace(row[2])
// 		deptName := strings.ToLower(strings.TrimSpace(row[3]))
// 		roleName := strings.ToLower(strings.TrimSpace(row[4]))
// 		employmentStatus := strings.TrimSpace(row[5])
// 		rawDate := strings.TrimSpace(row[6])

// 		// === VALIDATION ===
// 		if email == "" || fullName == "" {
// 			failedRows = append(failedRows, fmt.Sprintf("Row %d: email or full name empty", i+2))
// 			continue
// 		}

// 		// === CHECK DEPT NAME EXISTS ===
// 		deptID, ok := deptMap[deptName]
// 		if !ok {
// 			failedRows = append(failedRows,
// 				fmt.Sprintf("Row %d: unknown department name '%s'", i+2, row[3]))
// 			continue
// 		}

// 		// === CHECK ROLE NAME EXISTS ===
// 		roleID, ok := roleMap[roleName]
// 		if !ok {
// 			failedRows = append(failedRows,
// 				fmt.Sprintf("Row %d: unknown role name '%s'", i+2, row[4]))
// 			continue
// 		}

// 		// === PARSE JOINED DATE ===
// 		joinedDate := ""
// 		if rawDate != "" {
// 			if parsed, err := parseExcelDate(rawDate); err == nil {
// 				joinedDate = parsed
// 			} else {
// 				failedRows = append(failedRows, fmt.Sprintf("Row %d: invalid date '%s'", i+2, rawDate))
// 				continue
// 			}
// 		}

// 		// === BUILD REQUEST (NOW USING ID) ===
// 		req := dto.EmployeeRequest{
// 			Email:            email,
// 			IDCardNumber:     &idCard,
// 			FullName:         fullName,
// 			DepartmentID:     deptID.String(), // use ID
// 			RoleID:           roleID.String(), // use ID
// 			EmploymentStatus: employmentStatus,
// 			JoinedDate:       joinedDate,
// 		}

// 		// === CREATE EMPLOYEE ===
// 		resp, err := s.createEmployee(userID, companyProfileID, req, ipAddress)
// 		if err != nil {
// 			failedRows = append(failedRows, fmt.Sprintf("Row %d failed: %v", i+2, err))
// 			continue
// 		}

// 		if resp != nil {
// 			successList = append(successList, *resp)
// 			log.Printf("[INFO] Row %d imported successfully: %s", i+2, email)
// 		} else {
// 			failedRows = append(failedRows, fmt.Sprintf("Row %d: returned nil response", i+2))
// 		}
// 	}

// 	if err := s.DB.Transaction(func(tx *gorm.DB) error {
// 		action := fmt.Sprintf("Imported %d employees (failed %d)", len(successList), len(failedRows))
// 		return utils.LogAction(tx, userID, companyProfileID, action, ipAddress)
// 	}); err != nil {
// 		log.Printf("[WARN] Failed to log import action: %v", err)
// 	}

// 	if len(failedRows) > 0 {
// 		log.Printf("[WARN] Some rows failed to import:\n%s", strings.Join(failedRows, "\n"))
// 	}

// 	return successList, nil
// }

func (s *EmployeeManagementService) sheetExists(f *excelize.File, name string) bool {
	for _, n := range f.GetSheetList() {
		if n == name {
			return true
		}
	}
	return false
}

func (s *EmployeeManagementService) ExportEmployees(ctx context.Context, companyProfileID uuid.UUID) (*bytes.Buffer, error) {

	f := excelize.NewFile()
	sheet := "Employees"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{
		"Email", "Picture", "Full Name", "Birth Place", "Birth Date", "Gender",
		"KTP Number", "NPWP Number", "Marital Status", "Citizenship", "Religion",
		"Address", "Domicile Address", "Blood Type", "ID Card Number", "Employment Status",
		"Joined Date", "Resign Date", "Status", "Department", "Role", "Shift",
		"Phone Number", "Emergency Phone", "Last Education", "Education Institute",
		"Major", "Graduation Year", "Certification", "Spouse Name", "Children",
		"BPJS Kesehatan", "BPJS Ketenagakerjaan", "Height", "Weight", "Disease History",
		"Last Medical Check", "Bank Account Number", "Bank Name", "Bank Account Name",
		"Tax Status", "Basic Salary", "Allowances", "Total Income",
	}

	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
		style, _ := f.NewStyle(&excelize.Style{
			Font: &excelize.Font{Bold: true},
		})
		f.SetCellStyle(sheet, cell, cell, style)
	}

	// ==============================
	// ⛔ TANPA Repository
	// Gunakan Gorm Full Preload
	// ==============================

	var employees []models.Employee
	err := s.DB.WithContext(ctx).
		Preload("User").
		Preload("Department").
		Preload("Role").
		Preload("ShiftAssignments.Shift").
		Preload("CompanyProfile").
		Where("company_profile_id = ?", companyProfileID).
		Find(&employees).Error

	if err != nil {
		return nil, fmt.Errorf("failed to fetch employees: %w", err)
	}

	// ==============================
	//  Loop isi data baris
	// ==============================
	for i, emp := range employees {
		row := i + 2

		email := "-"
		if emp.User != nil {
			email = emp.User.Email
		}

		deptName, roleName, shiftName := "-", "-", "-"

		if emp.Department != nil {
			deptName = emp.Department.Name
		}

		if emp.Role != nil {
			roleName = emp.Role.Name
		}

		if len(emp.ShiftAssignments) > 0 && emp.ShiftAssignments[0].Shift != nil {
			shiftName = emp.ShiftAssignments[0].Shift.ShiftName
		}

		// ===========================================
		// Format tanggal
		// ===========================================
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

		// ==============================
		// Convert JSON StringField
		// ==============================
		certificationStr := "[]"
		childrenStr := "[]"

		if emp.Certification != nil && len(*emp.Certification) > 0 {
			certificationStr = string(*emp.Certification)
		}
		if emp.Children != nil && len(*emp.Children) > 0 {
			childrenStr = string(*emp.Children)
		}

		data := []interface{}{
			email, emp.Picture, emp.FullName, emp.BirthPlace, birthDate, emp.Gender,
			emp.KTPNumber, emp.NPWPNumber, emp.MaritalStatus, emp.Citizenship, emp.Religion,
			emp.Address, emp.DomicileAddress, emp.BloodType, emp.IDCardNumber, emp.EmploymentStatus,
			joinedDate, resignDate, emp.Status, deptName, roleName, shiftName,
			emp.PhoneNumber, emp.EmergencyPhone, emp.LastEducation, emp.EducationInstitute,
			emp.Major, emp.GraduationYear, certificationStr, emp.SpouseName, childrenStr,
			emp.BPJSForHealth, emp.BPJSForWork, emp.Height, emp.Weight, emp.DiseaseHistory,
			lastMedicalCheck, emp.BankAccountNumber, emp.BankName,
			emp.BankAccountName, emp.TaxStatus, emp.BasicSalary, emp.Allowances, emp.TotalIncome,
		}

		for j, val := range data {
			cell, _ := excelize.CoordinatesToCellName(j+1, row)
			f.SetCellValue(sheet, cell, cellValue(val))
		}
	}

	// Set auto width
	for i := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetColWidth(sheet, col, col, 20)
	}

	buf := new(bytes.Buffer)
	if err := f.Write(buf); err != nil {
		return nil, fmt.Errorf("failed to write excel: %w", err)
	}

	return buf, nil
}

// func (s *EmployeeManagementService) ExportEmployees(companyProfileID uuid.UUID) (*bytes.Buffer, error) {
// 	f := excelize.NewFile()
// 	sheet := "Employees"
// 	f.SetSheetName("Sheet1", sheet)

// 	headers := []string{
// 		"Email",
// 		"Picture",
// 		"Full Name",
// 		"Birth Place",
// 		"Birth Date",
// 		"Gender",
// 		"KTP Number",
// 		"NPWP Number",
// 		"Marital Status",
// 		"Citizenship",
// 		"Religion",
// 		"Address",
// 		"Domicile Address",
// 		"Blood Type",

// 		"ID Card Number",
// 		"Employment Status",
// 		"Joined Date",
// 		"Resign Date",
// 		"Status",
// 		"Department",
// 		"Role",
// 		"Shift",

// 		"Phone Number",
// 		"Emergency Phone",

// 		"Last Education",
// 		"Education Institute",
// 		"Major",
// 		"Graduation Year",
// 		"Certification",

// 		"Spouse Name",
// 		"Children",

// 		"BPJS Kesehatan",
// 		"BPJS Ketenagakerjaan",
// 		"Height",
// 		"Weight",
// 		"Disease History",
// 		"Last Medical Check",

// 		"Bank Account Number",
// 		"Bank Name",
// 		"Bank Account Name",
// 		"Tax Status",
// 		"Basic Salary",
// 		"Allowances",
// 		"Total Income",
// 	}

// 	for i, h := range headers {
// 		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
// 		f.SetCellValue(sheet, cell, h)
// 		style, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
// 		f.SetCellStyle(sheet, cell, cell, style)
// 	}

// 	var employees []models.Employee
// 	err := s.DB.
// 		Preload("User").
// 		Preload("Department").
// 		Preload("Role").
// 		Preload("EmployeeShifts.Shift", "employee_shifts.is_active = ?", true).
// 		Where("company_profile_id = ?", companyProfileID).
// 		Find(&employees).Error
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to fetch employees: %w", err)
// 	}

// 	for i, emp := range employees {
// 		row := i + 2

// 		email := ""
// 		if emp.User != nil {
// 			email = emp.User.Email
// 		}

// 		deptName, roleName, shiftName := "-", "-", "-"
// 		if emp.Department != nil {
// 			deptName = emp.Department.Name
// 		}
// 		if emp.Role != nil {
// 			roleName = emp.Role.Name
// 		}
// 		if len(emp.EmployeeShifts) > 0 && emp.EmployeeShifts[0].Shift != nil {
// 			shiftName = emp.EmployeeShifts[0].Shift.ShiftName
// 		}

// 		joinedDate := ""
// 		if emp.JoinedDate != nil {
// 			joinedDate = helpers.DateFormat(*emp.JoinedDate)
// 		}
// 		resignDate := ""
// 		if emp.ResignDate != nil {
// 			resignDate = helpers.DateFormat(*emp.ResignDate)
// 		}
// 		birthDate := ""
// 		if emp.BirthDate != nil {
// 			birthDate = helpers.DateFormat(*emp.BirthDate)
// 		}

// 		certificationStr := "-"
// 		if emp.Certification != nil {
// 			certificationStr = string(*emp.Certification)
// 			if certificationStr == "" {
// 				certificationStr = "[]"
// 			}
// 		}

// 		childrenStr := "-"
// 		if emp.Children != nil {
// 			childrenStr = string(*emp.Children)
// 			if childrenStr == "" {
// 				childrenStr = "[]"
// 			}
// 		}

// 		data := []interface{}{
// 			email,
// 			emp.Picture,
// 			emp.FullName,
// 			emp.BirthPlace,
// 			birthDate,
// 			emp.Gender,
// 			emp.KTPNumber,
// 			emp.NPWPNumber,
// 			emp.MaritalStatus,
// 			emp.Citizenship,
// 			emp.Religion,
// 			emp.Address,
// 			emp.DomicileAddress,
// 			emp.BloodType,

// 			emp.IDCardNumber,
// 			emp.EmploymentStatus,
// 			joinedDate,
// 			resignDate,
// 			emp.Status,
// 			deptName,
// 			roleName,
// 			shiftName,

// 			emp.PhoneNumber,
// 			emp.EmergencyPhone,

// 			emp.LastEducation,
// 			emp.EducationInstitute,
// 			emp.Major,
// 			emp.GraduationYear,
// 			certificationStr,

// 			emp.SpouseName,
// 			childrenStr,

// 			emp.BPJSForHealth,
// 			emp.BPJSForWork,
// 			emp.Height,
// 			emp.Weight,
// 			emp.DiseaseHistory,
// 			emp.LastMedicalCheck,

// 			emp.BankAccountNumber,
// 			emp.BankName,
// 			emp.BankAccountName,
// 			emp.TaxStatus,
// 			emp.BasicSalary,
// 			emp.Allowances,
// 			emp.TotalIncome,
// 		}

// 		for j, val := range data {
// 			cell, _ := excelize.CoordinatesToCellName(j+1, row)
// 			f.SetCellValue(sheet, cell, val)
// 		}
// 	}

// 	for i := range headers {
// 		col, _ := excelize.ColumnNumberToName(i + 1)
// 		f.SetColWidth(sheet, col, col, 20)
// 	}

// 	buf := new(bytes.Buffer)
// 	if err := f.Write(buf); err != nil {
// 		return nil, fmt.Errorf("failed to write Excel file: %w", err)
// 	}

// 	return buf, nil
// }

// func (s *EmployeeManagementService) SearchEmployees(userID, companyProfileID uuid.UUID, searchQuery string) (*dto.DataEmployee, error) {

// 	var employees []models.Employee

// 	query := s.DB.
// 		Model(&models.Employee{}).
// 		Joins("LEFT JOIN users ON users.id = employees.user_id").
// 		Joins("LEFT JOIN departments ON departments.id = employees.department_id").
// 		Joins("LEFT JOIN roles ON roles.id = employees.role_id").
// 		Preload("User").
// 		Preload("Department").
// 		Preload("Role").
// 		Preload("EmployeeShifts.Shift").
// 		Where("employees.company_profile_id = ?", companyProfileID)

// 	if strings.TrimSpace(searchQuery) != "" {
// 		p := "%" + strings.ToLower(strings.TrimSpace(searchQuery)) + "%"

// 		query = query.Where(`
//             LOWER(employees.full_name) LIKE ? OR
//             LOWER(users.email) LIKE ? OR
//             LOWER(departments.name) LIKE ? OR
//             LOWER(roles.name) LIKE ? OR
//             LOWER(employees.status) LIKE ? OR
//             LOWER(employees.employment_status) LIKE ? OR
//             LOWER(COALESCE(employees.phone_number, '')) LIKE ?
//         `, p, p, p, p, p, p, p)
// 	}

// 	if err := query.Find(&employees).Error; err != nil {
// 		return nil, fmt.Errorf("failed to search employees: %w", err)
// 	}

// 	var payloads []dto.EmployeePayload

// 	for _, emp := range employees {

// 		email := ""
// 		isVerified := false
// 		if emp.User != nil {
// 			email = emp.User.Email
// 			isVerified = emp.User.IsVerified
// 		}

// 		deptName := ""
// 		if emp.Department != nil {
// 			deptName = emp.Department.Name
// 		}

// 		roleName := ""
// 		if emp.Role != nil {
// 			roleName = emp.Role.Name
// 		}

// 		joinedDate := ""
// 		if emp.JoinedDate != nil {
// 			joinedDate = emp.JoinedDate.Format("2006-01-02")
// 		}

// 		phone := helpers.DerefString(emp.PhoneNumber)

// 		picture := helpers.DerefString(emp.Picture)

// 		var shiftDTO *dto.ShiftInfo

// 		if len(emp.ShiftAssignments) > 0 {
// 			var chosen *models.ShiftAssignment

// 			for i := range emp.ShiftAssignments {
// 				if emp.EmployeeShifts[i].IsActive && emp.EmployeeShifts[i].Shift != nil {
// 					chosen = &emp.EmployeeShifts[i]
// 					break
// 				}
// 			}

// 			if chosen == nil {
// 				for i := range emp.EmployeeShifts {
// 					if emp.EmployeeShifts[i].Shift != nil {
// 						chosen = &emp.EmployeeShifts[i]
// 						break
// 					}
// 				}
// 			}

// 			if chosen != nil && chosen.Shift != nil {

// 				shiftDTO = &dto.ShiftInfo{
// 					ID:        chosen.Shift.ID.String(),
// 					ShiftName: chosen.Shift.ShiftName,
// 					ShiftTime: fmt.Sprintf("%s - %s", chosen.Shift.StartTime, chosen.Shift.EndTime),
// 					RestTime:  chosen.Shift.RestTime,
// 				}
// 			}
// 		}

// 		payloads = append(payloads, dto.EmployeePayload{
// 			ID:               emp.ID.String(),
// 			CompanyName:      emp.CompanyProfile.Name,
// 			Email:            email,
// 			IsVerified:       isVerified,
// 			IDCardNumber:     helpers.DerefString(emp.IDCardNumber),
// 			FullName:         emp.FullName,
// 			DepartmentName:   deptName,
// 			RoleName:         roleName,
// 			EmploymentStatus: emp.EmploymentStatus,
// 			JoinedDate:       joinedDate,
// 			Status:           emp.Status,
// 			PhoneNumber:      phone,
// 			Picture:          picture,
// 			Shifts:           shiftDTO,
// 		})
// 	}

// 	return &dto.DataEmployee{
// 		Count: len(payloads),
// 		Data:  payloads,
// 	}, nil
// }

// endSessions signs a removed user out everywhere.
func (s *EmployeeManagementService) endSessions(ctx context.Context, userID uuid.UUID) {
	if userID == uuid.Nil {
		return
	}
	if err := utils.RevokeUserSessions(ctx, database.RedisClient, userID.String()); err != nil {
		log.Printf("[ERROR] revoke sessions of user %s: %v", userID, err)
		return
	}
	if err := database.RedisClient.Del(ctx, "user_profile_complete:"+userID.String()).Err(); err != nil {
		log.Printf("[WARN] clear profile cache of user %s: %v", userID, err)
	}
}

// cellValue turns the optional model fields into what Excel should show; passing
// a pointer to excelize would print its address.
func cellValue(value any) any {
	reflected := reflect.ValueOf(value)
	if reflected.Kind() != reflect.Pointer {
		return value
	}
	if reflected.IsNil() {
		return ""
	}
	element := reflected.Elem().Interface()
	if moment, ok := element.(time.Time); ok {
		return moment.Format("2006-01-02")
	}
	return element
}

// MaxImportRows keeps an import within the request timeout: every row hashes a
// password.
const MaxImportRows = 200

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// handOverWork moves plans and tasks of a leaving employee to the person removing
// them (or another colleague), so deleting the account does not delete team work.
func handOverWork(tx *gorm.DB, actorUserID, companyID, leavingID uuid.UUID) error {
	var successor models.Employee
	err := tx.Select("id").Where("company_profile_id = ? AND id <> ? AND user_id = ?", companyID, leavingID, actorUserID).
		First(&successor).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = tx.Select("id").Where("company_profile_id = ? AND id <> ?", companyID, leavingID).First(&successor).Error
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find successor: %w", err)
	}
	for _, model := range []any{&models.WorkPlan{}, &models.WorkTask{}} {
		if err := tx.Model(model).Where("created_by_id = ?", leavingID).UpdateColumn("created_by_id", successor.ID).Error; err != nil {
			return fmt.Errorf("hand over work: %w", err)
		}
	}
	return nil
}
