package services

import (
	"context"
	"errors"
	"fmt"
	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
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
	// Now is the clock; nil means time.Now.
	Now          func() time.Time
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
	now, location, err := s.now()
	if err != nil {
		return nil, err
	}

	var assignments []models.ShiftAssignment
	if err := s.DB.Preload("Shift.WorkDays").
		Where("employee_id = ? AND company_profile_id = ? AND is_active = ?", employeeID, companyProfileID, true).
		Find(&assignments).Error; err != nil {
		return nil, err
	}

	// Prefer the shift that accepts check-in now, then one scheduled today.
	var (
		chosen   *models.ShiftAssignment
		workDate time.Time
	)
	for index := range assignments {
		shift := assignments[index].Shift
		if shift == nil {
			continue
		}
		if date, ok := openWorkDate(shift, now, location); ok {
			chosen, workDate = &assignments[index], date
			break
		}
		if chosen == nil && shiftRunsOn(shift, dateOnly(now)) {
			chosen, workDate = &assignments[index], dateOnly(now)
		}
	}
	if chosen == nil {
		return nil, nil
	}

	shift := chosen.Shift
	var workDays []dto.WorkDaySimple
	for _, workDay := range shift.WorkDays {
		if workDay.Name == workDayNames[workDate.Weekday()] {
			workDays = append(workDays, dto.WorkDaySimple{ID: workDay.ID.String(), Name: workDay.Name})
		}
	}

	return &dto.GetEmployeeShiftResponse{
		ShiftAssignmentID: chosen.ID.String(),
		EmployeeID:        chosen.EmployeeID.String(),
		Shift: dto.ShiftInfo{
			ID:             shift.ID.String(),
			ShiftName:      shift.ShiftName,
			WorkDays:       workDays,
			DateStart:      helpers.DateFormat(shift.DateStart),
			DateEnd:        helpers.DateFormat(shift.DateEnd),
			ShiftStartTime: shift.ShiftStartTime.In(location).Format("15:04"),
			ShiftEndTime:   shift.ShiftEndTime.In(location).Format("15:04"),
			IsNightShift:   shift.IsNightShift,
			IsActive:       shift.IsActive,
		},
	}, nil
}

// attendanceContext loads the employee and checks the location against the rule.
func attendanceContext(tx *gorm.DB, employeeID, companyProfileID uuid.UUID, req dto.AttendanceRequest) (*models.Employee, *models.AttendanceRule, error) {
	var employee models.Employee
	if err := tx.First(&employee, "id = ? AND company_profile_id = ?", employeeID, companyProfileID).Error; err != nil {
		return nil, nil, errors.New("employee tidak ditemukan")
	}
	var rule models.AttendanceRule
	if err := tx.First(&rule, "company_profile_id = ?", companyProfileID).Error; err != nil {
		return nil, nil, errors.New("attendance rule tidak ditemukan")
	}
	if err := requireInsideOffice(&rule, req.Latitude, req.Longitude); err != nil {
		return nil, nil, err
	}
	return &employee, &rule, nil
}

func (s *AttendanceService) CheckInAttendance(userID, employeeID, companyProfileID uuid.UUID, req dto.AttendanceRequest) (*dto.AttendanceInfo, error) {
	now, location, err := s.now()
	if err != nil {
		return nil, err
	}
	shiftID, err := uuid.Parse(req.ShiftID)
	if err != nil {
		return nil, errShiftNotOpen
	}

	var info dto.AttendanceInfo
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		employee, rule, err := attendanceContext(tx, employeeID, companyProfileID, req)
		if err != nil {
			return err
		}

		var assignment models.ShiftAssignment
		err = tx.Preload("Shift.WorkDays").
			Where("employee_id = ? AND company_profile_id = ? AND shift_id = ? AND is_active = ?", employeeID, companyProfileID, shiftID, true).
			First(&assignment).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errShiftNotOpen
		}
		if err != nil {
			return err
		}
		shift := assignment.Shift
		if shift == nil {
			return errShiftNotOpen
		}
		workDate, ok := openWorkDate(shift, now, location)
		if !ok {
			return errShiftNotOpen
		}

		var existing int64
		if err := tx.Model(&models.Attendance{}).
			Where("employee_id = ? AND shift_id = ? AND date = ?", employeeID, shiftID, workDate).
			Count(&existing).Error; err != nil {
			return err
		}
		if existing > 0 {
			return errAlreadyCheckedIn
		}

		start, _ := shiftWindow(shift, workDate, location)
		note := "tepat waktu"
		if now.After(start.Add(time.Duration(rule.MaxLateMinutes) * time.Minute)) {
			note = fmt.Sprintf("terlambat %d menit", int(now.Sub(start).Minutes()))
		}

		attendance := models.Attendance{
			ID:               uuid.New(),
			EmployeeID:       employeeID,
			ShiftID:          shift.ID,
			CompanyProfileID: companyProfileID,
			AttendanceRuleID: rule.ID,
			Date:             workDate,
			CheckInTime:      &now,
			StatusCheckIn:    "Absen Masuk",
			CheckInNote:      &note,
			Latitude:         req.Latitude,
			Longitude:        req.Longitude,
		}
		// The unique index on (employee, shift, date) stops a parallel request.
		if err := tx.Create(&attendance).Error; err != nil {
			return err
		}

		info = attendanceInfo(attendance, shift, employee, location)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &info, nil
}

func (s *AttendanceService) CheckOutAttendance(userID, employeeID, companyProfileID uuid.UUID, req dto.AttendanceRequest) (*dto.AttendanceInfo, error) {
	now, location, err := s.now()
	if err != nil {
		return nil, err
	}
	shiftID, err := uuid.Parse(req.ShiftID)
	if err != nil {
		return nil, errNotCheckedIn
	}

	var info dto.AttendanceInfo
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		employee, _, err := attendanceContext(tx, employeeID, companyProfileID, req)
		if err != nil {
			return err
		}

		// Based on the attendance record, so that a changed assignment or an
		// overnight shift does not block check-out.
		var attendance models.Attendance
		err = tx.Preload("Shift").
			Where("employee_id = ? AND company_profile_id = ? AND shift_id = ?", employeeID, companyProfileID, shiftID).
			Order("date DESC").
			First(&attendance).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errNotCheckedIn
		}
		if err != nil {
			return err
		}
		shift := attendance.Shift
		if shift == nil || attendance.CheckInTime == nil {
			return errNotCheckedIn
		}
		if attendance.CheckOutTime != nil {
			if dateOnly(attendance.Date).Before(dateOnly(now)) {
				return errNotCheckedIn
			}
			return errAlreadyCheckedOut
		}

		_, end := shiftWindow(shift, dateOnly(attendance.Date), location)
		if now.After(end.Add(checkOutGrace)) {
			return errCheckOutClosed
		}
		note := "tepat waktu"
		if now.Before(end) {
			note = fmt.Sprintf("pulang lebih awal %d menit", int(end.Sub(now).Minutes()))
		}
		duration := now.Sub(*attendance.CheckInTime)

		result := tx.Model(&models.Attendance{}).
			Where("id = ? AND check_out_time IS NULL", attendance.ID).
			Updates(map[string]any{
				"check_out_time":     now,
				"status_check_out":   "Absen Keluar",
				"check_out_note":     note,
				"work_duration_time": duration,
				"updated_at":         now,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errAlreadyCheckedOut
		}
		attendance.CheckOutTime = &now
		attendance.StatusCheckOut = "Absen Keluar"
		attendance.CheckOutNote = &note
		attendance.WorkDurationTime = &duration

		info = attendanceInfo(attendance, shift, employee, location)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &info, nil
}

func attendanceInfo(attendance models.Attendance, shift *models.Shift, employee *models.Employee, location *time.Location) dto.AttendanceInfo {
	clock := func(moment *time.Time) *string {
		if moment == nil {
			return nil
		}
		value := moment.In(location).Format("15:04:05")
		return &value
	}
	var workDuration *string
	if d := attendance.WorkDurationTime; d != nil {
		value := fmt.Sprintf("%02d:%02d:%02d", int(d.Hours()), int(d.Minutes())%60, int(d.Seconds())%60)
		workDuration = &value
	}

	return dto.AttendanceInfo{
		ID:             attendance.ID.String(),
		EmployeeID:     employee.ID.String(),
		ShiftID:        shift.ID.String(),
		ShiftName:      shift.ShiftName,
		StartTime:      shift.ShiftStartTime.In(location).Format("15:04"),
		EndTime:        shift.ShiftEndTime.In(location).Format("15:04"),
		IDCardNumber:   helpers.DerefString(employee.IDCardNumber),
		EmployeeName:   employee.FullName,
		Date:           helpers.DateFormat(attendance.Date),
		CheckInTime:    clock(attendance.CheckInTime),
		StatusCheckIn:  attendance.StatusCheckIn,
		CheckInNote:    attendance.CheckInNote,
		CheckOutTime:   clock(attendance.CheckOutTime),
		StatusCheckOut: attendance.StatusCheckOut,
		CheckOutNote:   attendance.CheckOutNote,
		WorkDuration:   workDuration,
		Latitude:       attendance.Latitude,
		Longitude:      attendance.Longitude,
	}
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

	if err := q.Scopes(utils.Paginate(ctx)).Find(&attendances).Error; err != nil {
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
