package services

import (
	"errors"
	"fmt"
	"time"

	"humadify/internal/models"
	"humadify/internal/utils"
)

const (
	// checkInOpensBefore is how long before the shift starts check-in is accepted.
	checkInOpensBefore = 2 * time.Hour
	// checkOutGrace is how long after the shift ends check-out is accepted.
	checkOutGrace = 6 * time.Hour
)

var workDayNames = map[time.Weekday]string{
	time.Sunday:    "Minggu",
	time.Monday:    "Senin",
	time.Tuesday:   "Selasa",
	time.Wednesday: "Rabu",
	time.Thursday:  "Kamis",
	time.Friday:    "Jumat",
	time.Saturday:  "Sabtu",
}

// now returns the current time in the attendance timezone.
func (s *AttendanceService) now() (time.Time, *time.Location, error) {
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.Time{}, nil, fmt.Errorf("load timezone: %w", err)
	}
	clock := time.Now
	if s.Now != nil {
		clock = s.Now
	}
	return clock().In(location), location, nil
}

// shiftWindow places the shift clock times on a work date. A shift that does not
// end after it starts ends on the following day.
func shiftWindow(shift *models.Shift, workDate time.Time, location *time.Location) (start, end time.Time) {
	at := func(clock time.Time) time.Time {
		local := clock.In(location)
		return time.Date(workDate.Year(), workDate.Month(), workDate.Day(), local.Hour(), local.Minute(), 0, 0, location)
	}
	start, end = at(shift.ShiftStartTime), at(shift.ShiftEndTime)
	if !end.After(start) {
		end = end.AddDate(0, 0, 1)
	}
	return start, end
}

// shiftRunsOn reports whether the shift is scheduled on the calendar date.
func shiftRunsOn(shift *models.Shift, date time.Time) bool {
	if !shift.IsActive || date.Before(dateOnly(shift.DateStart.UTC())) || date.After(dateOnly(shift.DateEnd.UTC())) {
		return false
	}
	for _, workDay := range shift.WorkDays {
		if workDay.Name == workDayNames[date.Weekday()] {
			return true
		}
	}
	return false
}

// openWorkDate finds the work date whose check-in window contains now. It can be
// yesterday for an overnight shift.
func openWorkDate(shift *models.Shift, now time.Time, location *time.Location) (time.Time, bool) {
	today := dateOnly(now)
	for _, offset := range []int{-1, 0, 1} {
		date := today.AddDate(0, 0, offset)
		start, end := shiftWindow(shift, date, location)
		if shiftRunsOn(shift, date) && !now.Before(start.Add(-checkInOpensBefore)) && now.Before(end) {
			return date, true
		}
	}
	return time.Time{}, false
}

// requireInsideOffice enforces the geofence of the attendance rule.
func requireInsideOffice(rule *models.AttendanceRule, latitude, longitude *float64) error {
	if latitude == nil || longitude == nil || *latitude < -90 || *latitude > 90 || *longitude < -180 || *longitude > 180 {
		return ErrLocationRequired
	}
	if !utils.IsWithinRadius(*latitude, *longitude, rule) {
		return ErrOutsideOffice
	}
	return nil
}

var (
	errAlreadyCheckedIn  = errors.New("anda sudah check-in hari ini")
	errNotCheckedIn      = errors.New("belum melakukan check-in")
	errAlreadyCheckedOut = errors.New("anda sudah check-out hari ini")
	errCheckOutClosed    = errors.New("batas waktu check-out sudah lewat")
	errShiftNotOpen      = errors.New("shift tidak aktif saat ini untuk employee ini")
)
