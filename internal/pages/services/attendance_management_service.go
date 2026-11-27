package services

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
)

type AttendanceManagementServiceInterface interface {
	DataAttendance(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataAttendance, error)
	// SearchAttendanceEmployee(companyProfileID uuid.UUID, searchQuery string, date string, attendanceType string, status string) (*dto.DataAttendance, error)
	// FilterAttendanceByMonth(companyProfileID uuid.UUID, month int, year int) (*dto.DataAttendance, error)
	// DownloadAttendances(companyID uuid.UUID, req *dto.AttendanceDownloadRequest) ([]byte, string, error)
}

type AttendanceManagementService struct {
	DB *gorm.DB
}

func NewAttendanceManagementService(db *gorm.DB) AttendanceManagementServiceInterface {
	return &AttendanceManagementService{
		DB: db,
	}
}

func (s *AttendanceManagementService) DataAttendance(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataAttendance, error) {
	var attendances []models.Attendance

	err := s.DB.WithContext(ctx).
		Preload("Employee").
		Preload("Shift").
		Where("company_profile_id = ?", companyProfileID).
		Scopes(utils.Paginate(ctx)).
		Order("created_at DESC").
		Find(&attendances).Error

	if err != nil {
		return nil, fmt.Errorf("failed to get attendance records: %w", err)
	}

	var total int64
	if err := s.DB.WithContext(ctx).Model(&models.Attendance{}).Where("company_profile_id = ?", companyProfileID).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count attendance records: %w", err)
	}

	result := make([]dto.AttendanceInfo, 0, len(attendances))

	for _, a := range attendances {
		var idCard, employeeName string
		if a.Employee != nil {
			employeeName = a.Employee.FullName
			if a.Employee.IDCardNumber != nil {
				idCard = *a.Employee.IDCardNumber
			}
		}

		var shiftName, startTime, endTime string
		if a.Shift != nil {
			shiftName = a.Shift.ShiftName
			startTime = a.Shift.ShiftStartTime.Format("15:04")
			endTime = a.Shift.ShiftEndTime.Format("15:04")
		}

		var checkIn, checkOut *string
		if a.CheckInTime != nil {
			t := a.CheckInTime.Format("15:04:05")
			checkIn = &t
		}
		if a.CheckOutTime != nil {
			t := a.CheckOutTime.Format("15:04:05")
			checkOut = &t
		}

		var workDuration *string
		if a.WorkDurationTime != nil {
			d := *a.WorkDurationTime
			h := int(d.Hours())
			m := int(d.Minutes()) % 60
			s := int(d.Seconds()) % 60
			str := fmt.Sprintf("%02d:%02d:%02d", h, m, s)
			workDuration = &str
		}

		info := dto.AttendanceInfo{
			ID:             a.ID.String(),
			EmployeeID:     a.EmployeeID.String(),
			ShiftID:        a.ShiftID.String(),
			ShiftName:      shiftName,
			StartTime:      startTime,
			EndTime:        endTime,
			IDCardNumber:   idCard,
			EmployeeName:   employeeName,
			Date:           helpers.DateFormat(a.Date),
			CheckInTime:    checkIn,
			StatusCheckIn:  a.StatusCheckIn,
			CheckInNote:    a.CheckInNote,
			CheckOutTime:   checkOut,
			StatusCheckOut: a.StatusCheckOut,
			CheckOutNote:   a.CheckOutNote,
			WorkDuration:   workDuration,
			Latitude:       a.Latitude,
			Longitude:      a.Longitude,
		}

		result = append(result, info)
	}

	return &dto.DataAttendance{
		Count: int(total),
		Data:  result,
	}, nil
}

// func (s *AttendanceManagementService) SearchAttendanceEmployee(companyProfileID uuid.UUID, searchQuery string, date string, attendanceType string, status string) (*dto.DataAttendance, error) {
// 	var (
// 		attendances []models.Attendance
// 		payloads    []dto.AttendancePayload
// 	)

// 	query := s.DB.
// 		Model(&models.Attendance{}).
// 		Joins("LEFT JOIN employees ON employees.id = attendances.employee_id").
// 		Joins("LEFT JOIN shifts ON shifts.id = attendances.shift_id").
// 		Preload("Employee").
// 		Preload("Shift").
// 		Where("attendances.company_profile_id = ?", companyProfileID)

// 	if strings.TrimSpace(searchQuery) != "" {
// 		p := "%" + strings.ToLower(strings.TrimSpace(searchQuery)) + "%"
// 		query = query.Where(`
// 			LOWER(employees.full_name) LIKE ? OR
// 			LOWER(shifts.name) LIKE ? OR
// 			LOWER(attendances.type) LIKE ? OR
// 			LOWER(attendances.attendance_status) LIKE ? OR
// 			TO_CHAR(attendances.date, 'YYYY-MM-DD') LIKE ?`,
// 			p, p, p, p, p,
// 		)
// 	}

// 	if date != "" {
// 		if parsedDate, err := time.Parse("2006-01-02", date); err == nil {
// 			query = query.Where("DATE(attendances.date) = ?", parsedDate.Format("2006-01-02"))
// 		}
// 	}

// 	if attendanceType != "" {
// 		query = query.Where("LOWER(attendances.type) = LOWER(?)", attendanceType)
// 	}

// 	if status != "" {
// 		query = query.Where("LOWER(attendances.attendance_status) = LOWER(?)", status)
// 	}

// 	if err := query.
// 		Order("attendances.date DESC, attendances.created_at DESC").
// 		Find(&attendances).Error; err != nil {
// 		return nil, fmt.Errorf("failed to search attendance records: %w", err)
// 	}

// 	for _, a := range attendances {
// 		shiftName := ""
// 		if a.Shift.ID != uuid.Nil {
// 			shiftName = a.Shift.ShiftName
// 		}
// 		employeeName := ""
// 		if a.Employee.ID != uuid.Nil {
// 			employeeName = a.Employee.FullName
// 		}

// 		res := dto.MapAttendanceResponse(&a, shiftName, employeeName)
// 		payloads = append(payloads, dto.AttendancePayload{
// 			ID:               res.ID,
// 			CompanyProfileID: res.CompanyProfileID,
// 			EmployeeID:       res.EmployeeID,
// 			ShiftID:          res.ShiftID,
// 			EmployeeName:     res.EmployeeName,
// 			ShiftName:        res.ShiftName,
// 			Date:             res.Date,
// 			Type:             res.Type,
// 			CheckInTime:      res.CheckInTime,
// 			CheckOutTime:     res.CheckOutTime,
// 			AttendanceStatus: res.AttendanceStatus,
// 			IpAddress:        res.IpAddress,
// 			Latitude:         res.Latitude,
// 			Longitude:        res.Longitude,
// 			IsAutoGenerated:  res.IsAutoGenerated,
// 			Source:           res.Source,
// 			Notes:            res.Notes,
// 		})
// 	}

// 	result := &dto.DataAttendance{
// 		Count: len(payloads),
// 		Data:  payloads,
// 	}

// 	return result, nil
// }

// func (s *AttendanceManagementService) FilterAttendanceByMonth(companyProfileID uuid.UUID, month int, year int) (*dto.DataAttendance, error) {
// 	var (
// 		attendances []models.Attendance
// 		payloads    []dto.AttendancePayload
// 	)

// 	query := s.DB.
// 		Model(&models.Attendance{}).
// 		Joins("LEFT JOIN employees ON employees.id = attendances.employee_id").
// 		Joins("LEFT JOIN shifts ON shifts.id = attendances.shift_id").
// 		Preload("Employee").
// 		Preload("Shift").
// 		Where("attendances.company_profile_id = ?", companyProfileID)

// 	if month >= 1 && month <= 12 {
// 		query = query.Where("EXTRACT(MONTH FROM attendances.date) = ?", month)
// 	}
// 	if year > 0 {
// 		query = query.Where("EXTRACT(YEAR FROM attendances.date) = ?", year)
// 	}

// 	if err := query.
// 		Order("attendances.date DESC, attendances.created_at DESC").
// 		Find(&attendances).Error; err != nil {
// 		return nil, fmt.Errorf("failed to filter attendance by month: %w", err)
// 	}

// 	for _, a := range attendances {
// 		shiftName := ""
// 		if a.Shift.ID != uuid.Nil {
// 			shiftName = a.Shift.ShiftName
// 		}
// 		employeeName := ""
// 		if a.Employee.ID != uuid.Nil {
// 			employeeName = a.Employee.FullName
// 		}

// 		res := dto.MapAttendanceResponse(&a, shiftName, employeeName)
// 		payloads = append(payloads, dto.AttendancePayload{
// 			ID:               res.ID,
// 			CompanyProfileID: res.CompanyProfileID,
// 			EmployeeID:       res.EmployeeID,
// 			ShiftID:          res.ShiftID,
// 			EmployeeName:     res.EmployeeName,
// 			ShiftName:        res.ShiftName,
// 			Date:             res.Date,
// 			Type:             res.Type,
// 			CheckInTime:      res.CheckInTime,
// 			CheckOutTime:     res.CheckOutTime,
// 			AttendanceStatus: res.AttendanceStatus,
// 			IpAddress:        res.IpAddress,
// 			Latitude:         res.Latitude,
// 			Longitude:        res.Longitude,
// 			IsAutoGenerated:  res.IsAutoGenerated,
// 			Source:           res.Source,
// 			Notes:            res.Notes,
// 		})
// 	}

// 	result := &dto.DataAttendance{
// 		Count: len(payloads),
// 		Data:  payloads,
// 	}

// 	return result, nil
// }

// func (s *AttendanceManagementService) DownloadAttendances(companyID uuid.UUID, req *dto.AttendanceDownloadRequest) ([]byte, string, error) {
// 	var attendances []models.Attendance

// 	query := s.DB.Preload("Employee").Preload("Shift").
// 		Where("company_profile_id = ?", companyID)

// 	if req.Month != nil {
// 		query = query.Where("EXTRACT(MONTH FROM date) = ?", *req.Month)
// 	}

// 	if err := query.Order("date asc").Find(&attendances).Error; err != nil {
// 		return nil, "", err
// 	}

// 	if req.Format == "csv" {
// 		return generateAttendanceCSV(attendances)
// 	}

// 	return generateAttendancePDF(attendances)
// }

// func generateAttendanceCSV(data []models.Attendance) ([]byte, string, error) {
// 	var buf bytes.Buffer
// 	writer := csv.NewWriter(&buf)

// 	header := []string{"Employee Name", "Shift", "Date", "Type", "CheckIn", "CheckOut", "Status", "IP", "Source", "Notes"}
// 	writer.Write(header)

// 	for _, a := range data {
// 		writer.Write([]string{
// 			a.Employee.FullName,
// 			a.Shift.ShiftName,
// 			a.Date.Format("23 January 2006"),
// 			a.Type,
// 			helpers.SafeTimeString(a.CheckInTime),
// 			helpers.SafeTimeString(a.CheckOutTime),
// 			a.AttendanceStatus,
// 			a.IpAddress,
// 			a.Source,
// 			a.Notes,
// 		})
// 	}

// 	writer.Flush()
// 	return buf.Bytes(), "attendance.csv", nil
// }

// func generateAttendancePDF(data []models.Attendance) ([]byte, string, error) {
// 	pdf := gofpdf.New("P", "mm", "A4", "")
// 	pdf.AddPage()
// 	pdf.SetFont("Arial", "B", 14)
// 	pdf.Cell(40, 10, "Attendance Report")
// 	pdf.Ln(12)

// 	pdf.SetFont("Arial", "", 10)
// 	for _, a := range data {
// 		pdf.CellFormat(0, 8,
// 			fmt.Sprintf("%s | %s | %s | %s | %s - %s | %s | %s",
// 				a.Employee.FullName,
// 				a.Shift.ShiftName,
// 				helpers.DateFormat(a.Date),
// 				a.Type,
// 				helpers.SafeTimeString(a.CheckInTime),
// 				helpers.SafeTimeString(a.CheckOutTime),
// 				a.AttendanceStatus,
// 				a.Source,
// 			),
// 			"", 1, "", false, 0, "",
// 		)
// 	}

// 	var buf bytes.Buffer
// 	err := pdf.Output(&buf)
// 	if err != nil {
// 		return nil, "", err
// 	}

// 	return buf.Bytes(), "attendance.pdf", nil
// }
