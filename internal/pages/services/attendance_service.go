package services

import (
	"context"
	"errors"
	"fmt"
	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AttendanceServiceInterface interface {
	GetEmployeeActiveShift(userID, employeeID, companyProfileID uuid.UUID) (*dto.GetEmployeeShiftResponse, error)
	GetAttendanceHistory(ctx context.Context, employeeID, companyProfileID uuid.UUID) (*dto.DataAttendance, error)

	CheckInAttendance(userID, employeeID, companyProfileID uuid.UUID, req dto.AttendanceRequest) (*dto.AttendanceInfo, error)
	CheckOutAttendance(userID, employeeID, companyProfileID uuid.UUID, req dto.AttendanceRequest) (*dto.AttendanceInfo, error)
}

type AttendanceService struct {
	DB           *gorm.DB
	ShiftService *ShiftService
}

func NewAttendanceService(db *gorm.DB, shiftService *ShiftService) AttendanceServiceInterface {
	return &AttendanceService{
		DB:           db,
		ShiftService: shiftService,
	}
}

func (s *AttendanceService) GetEmployeeActiveShift(userID, employeeID, companyProfileID uuid.UUID) (*dto.GetEmployeeShiftResponse, error) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(loc)
	today := now.Truncate(24 * time.Hour)

	dayMap := map[time.Weekday]string{
		time.Sunday:    "Minggu",
		time.Monday:    "Senin",
		time.Tuesday:   "Selasa",
		time.Wednesday: "Rabu",
		time.Thursday:  "Kamis",
		time.Friday:    "Jumat",
		time.Saturday:  "Sabtu",
	}
	todayWorkDayName, exists := dayMap[now.Weekday()]
	if !exists {
		return nil, errors.New("error: hari tidak valid")
	}

	var empShift models.ShiftAssignment

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		return tx.
			Preload("Shift", func(db *gorm.DB) *gorm.DB {
				return db.Where("? BETWEEN date_start AND date_end", today)
			}).
			Preload("Shift.WorkDays", "name = ?", todayWorkDayName).
			Where("employee_id = ?", employeeID).
			Where("company_profile_id = ?", companyProfileID).
			Where("is_active = ?", true).
			First(&empShift).Error
	})

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	if empShift.Shift == nil || len(empShift.Shift.WorkDays) == 0 {
		return nil, nil
	}

	workDaysSimple := make([]dto.WorkDaySimple, len(empShift.Shift.WorkDays))
	for i, wd := range empShift.Shift.WorkDays {
		workDaysSimple[i] = dto.WorkDaySimple{
			ID:   wd.ID.String(),
			Name: wd.Name,
		}
	}

	response := &dto.GetEmployeeShiftResponse{
		ShiftAssignmentID: empShift.ID.String(),
		EmployeeID:        empShift.EmployeeID.String(),
		Shift: dto.ShiftInfo{
			ID:             empShift.Shift.ID.String(),
			ShiftName:      empShift.Shift.ShiftName,
			WorkDays:       workDaysSimple,
			DateStart:      helpers.DateFormat(empShift.Shift.DateStart),
			DateEnd:        helpers.DateFormat(empShift.Shift.DateEnd),
			ShiftStartTime: empShift.Shift.ShiftStartTime.Format("15:04"),
			ShiftEndTime:   empShift.Shift.ShiftEndTime.Format("15:04"),
			IsNightShift:   empShift.Shift.IsNightShift,
			IsActive:       empShift.Shift.IsActive,
		},
	}

	return response, nil
}

func (s *AttendanceService) CheckInAttendance(userID, employeeID, companyProfileID uuid.UUID, req dto.AttendanceRequest) (*dto.AttendanceInfo, error) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(loc)
	todayDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	todayTime := now.Truncate(24 * time.Hour)

	var info dto.AttendanceInfo

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee
		if err := tx.First(&employee, "id = ? AND company_profile_id = ?", employeeID, companyProfileID).Error; err != nil {
			return errors.New("employee tidak ditemukan")
		}

		var empShift models.ShiftAssignment
		if err := tx.
			Joins("JOIN shifts ON shifts.id = shift_assignments.shift_id").
			Preload("Shift").
			Where(`
				shift_assignments.employee_id = ?
				AND shift_assignments.shift_id = ?
				AND shift_assignments.is_active = TRUE
				AND shifts.date_start <= ?
				AND shifts.date_end >= ?
			`, employeeID, req.ShiftID, todayTime, todayTime).
			First(&empShift).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("shift tidak aktif hari ini untuk employee ini")
			}
			return err
		}

		shift := empShift.Shift

		var rule models.AttendanceRule
		if err := tx.First(&rule, "company_profile_id = ?", companyProfileID).Error; err != nil {
			return errors.New("attendance rule tidak ditemukan")
		}

		var existing models.Attendance
		err := tx.Where(`
			employee_id = ? AND shift_id = ? AND check_in_time::date = ?
		`, employeeID, req.ShiftID, todayDate).First(&existing).Error

		if err == nil {
			return errors.New("anda sudah check-in hari ini")
		}

		shiftStartTime := shift.ShiftStartTime.In(loc)
		shiftStart := time.Date(now.Year(), now.Month(), now.Day(), shiftStartTime.Hour(), shiftStartTime.Minute(), 0, 0, loc)
		allowedLate := shiftStart.Add(time.Minute * time.Duration(rule.MaxLateMinutes))

		statusCheckIn := "Absen Masuk"
		notes := "tepat waktu"
		if now.After(allowedLate) {
			diff := now.Sub(shiftStart)
			notes = fmt.Sprintf("terlambat %d menit", int(diff.Minutes()))
		}

		attendance := models.Attendance{
			ID:               uuid.New(),
			EmployeeID:       employeeID,
			ShiftID:          shift.ID,
			CompanyProfileID: companyProfileID,
			AttendanceRuleID: rule.ID,
			Date:             now,
			CheckInTime:      &now,
			StatusCheckIn:    statusCheckIn,
			CheckInNote:      &notes,
			StatusCheckOut:   "",
			Latitude:         req.Latitude,
			Longitude:        req.Longitude,
		}

		if err := tx.Create(&attendance).Error; err != nil {
			return err
		}

		var idCard string
		if employee.IDCardNumber != nil {
			idCard = *employee.IDCardNumber
		}

		var checkInTimeStr *string
		if attendance.CheckInTime != nil {
			temp := attendance.CheckInTime.Format("15:04:05")
			checkInTimeStr = &temp
		}

		info = dto.AttendanceInfo{
			ID:             attendance.ID.String(),
			EmployeeID:     employee.ID.String(),
			ShiftID:        shift.ID.String(),
			ShiftName:      shift.ShiftName,
			StartTime:      shift.ShiftStartTime.Format("15:04"),
			EndTime:        shift.ShiftEndTime.Format("15:04"),
			IDCardNumber:   idCard,
			EmployeeName:   employee.FullName,
			Date:           helpers.DateFormat(attendance.Date),
			CheckInTime:    checkInTimeStr,
			StatusCheckIn:  attendance.StatusCheckIn,
			CheckInNote:    attendance.CheckInNote,
			StatusCheckOut: attendance.StatusCheckOut,
			Latitude:       attendance.Latitude,
			Longitude:      attendance.Longitude,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &info, nil
}

func (s *AttendanceService) CheckOutAttendance(userID, employeeID, companyProfileID uuid.UUID, req dto.AttendanceRequest) (*dto.AttendanceInfo, error) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(loc)
	todayDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	todayTime := now.Truncate(24 * time.Hour)

	var info dto.AttendanceInfo

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee
		if err := tx.First(&employee, "id = ? AND company_profile_id = ?", employeeID, companyProfileID).Error; err != nil {
			return errors.New("employee tidak ditemukan")
		}

		var empShift models.ShiftAssignment
		if err := tx.
			Joins("JOIN shifts ON shifts.id = shift_assignments.shift_id").
			Preload("Shift").
			Where(`
				shift_assignments.employee_id = ?
				AND shift_assignments.shift_id = ?
				AND shift_assignments.is_active = TRUE
				AND shifts.date_start <= ?
				AND shifts.date_end >= ?
			`, employeeID, req.ShiftID, todayTime, todayTime).
			First(&empShift).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("shift tidak aktif hari ini untuk employee ini")
			}
			return err
		}

		shift := empShift.Shift

		var attendance models.Attendance
		if err := tx.Where(`
			employee_id = ? AND shift_id = ? AND check_in_time::date = ?
		`, employeeID, req.ShiftID, todayDate).First(&attendance).Error; err != nil {
			return errors.New("belum melakukan check-in hari ini")
		}

		if attendance.CheckOutTime != nil {
			return errors.New("anda sudah check-out hari ini")
		}

		var workDuration *time.Duration
		if attendance.CheckInTime != nil {
			duration := now.Sub(*attendance.CheckInTime)
			workDuration = &duration
		}

		shiftEndTime := shift.ShiftEndTime.In(loc)
		shiftEnd := time.Date(now.Year(), now.Month(), now.Day(), shiftEndTime.Hour(), shiftEndTime.Minute(), 0, 0, loc)

		checkOutNote := "tepat waktu"
		if now.Before(shiftEnd) {
			diff := shiftEnd.Sub(now)
			checkOutNote = fmt.Sprintf("pulang lebih awal %d menit", int(diff.Minutes()))
		}

		attendance.CheckOutTime = &now
		attendance.StatusCheckOut = "Absen Keluar"
		attendance.CheckOutNote = &checkOutNote
		attendance.WorkDurationTime = workDuration

		if err := tx.Save(&attendance).Error; err != nil {
			return err
		}

		var idCard string
		if employee.IDCardNumber != nil {
			idCard = *employee.IDCardNumber
		}

		workDurationStr := ""
		if workDuration != nil {
			h := int(workDuration.Hours())
			m := int(workDuration.Minutes()) % 60
			s := int(workDuration.Seconds()) % 60
			workDurationStr = fmt.Sprintf("%02d:%02d:%02d", h, m, s)
		}

		var checkInTimeStr *string
		if attendance.CheckInTime != nil {
			temp := attendance.CheckInTime.Format("15:04:05")
			checkInTimeStr = &temp
		}

		var checkOutTimeStr *string
		if attendance.CheckOutTime != nil {
			temp := attendance.CheckOutTime.Format("15:04:05")
			checkOutTimeStr = &temp
		}

		info = dto.AttendanceInfo{
			ID:             attendance.ID.String(),
			EmployeeID:     employee.ID.String(),
			ShiftID:        shift.ID.String(),
			ShiftName:      shift.ShiftName,
			StartTime:      shift.ShiftStartTime.Format("15:04"),
			EndTime:        shift.ShiftEndTime.Format("15:04"),
			IDCardNumber:   idCard,
			EmployeeName:   employee.FullName,
			Date:           helpers.DateFormat(attendance.Date),
			CheckInTime:    checkInTimeStr,
			StatusCheckIn:  attendance.StatusCheckIn,
			CheckInNote:    attendance.CheckInNote,
			CheckOutTime:   checkOutTimeStr,
			StatusCheckOut: attendance.StatusCheckOut,
			CheckOutNote:   attendance.CheckOutNote,
			WorkDuration:   &workDurationStr,
			Latitude:       attendance.Latitude,
			Longitude:      attendance.Longitude,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &info, nil
}

func (s *AttendanceService) GetAttendanceHistory(ctx context.Context, employeeID, companyProfileID uuid.UUID) (*dto.DataAttendance, error) {
	var attendances []models.Attendance
	var total int64

	q := s.DB.
		Model(&models.Attendance{}).
		Preload("Shift").
		Preload("Employee").
		Where("employee_id = ? AND company_profile_id = ?", employeeID, companyProfileID).
		Order("date DESC")

	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}

	if err := q.Find(&attendances).Error; err != nil {
		return nil, err
	}

	result := make([]dto.AttendanceInfo, 0, len(attendances))

	for _, a := range attendances {
		var empName, idCard string
		if a.Employee != nil {
			empName = a.Employee.FullName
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

		result = append(result, dto.AttendanceInfo{
			ID:             a.ID.String(),
			EmployeeID:     a.EmployeeID.String(),
			ShiftID:        a.ShiftID.String(),
			ShiftName:      shiftName,
			StartTime:      startTime,
			EndTime:        endTime,
			IDCardNumber:   idCard,
			EmployeeName:   empName,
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
		})
	}

	return &dto.DataAttendance{
		Count: int(total),
		Data:  result,
	}, nil
}
