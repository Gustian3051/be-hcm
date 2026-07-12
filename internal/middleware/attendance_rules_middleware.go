package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"time"

	"humadify/internal/dto"
	"humadify/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ShiftRule struct {
	OfficeLatitude  *float64 `json:"officeLatitude"`
	OfficeLongitude *float64 `json:"officeLongitude"`
	RadiusMeters    int      `json:"radiusMeters"`
	AllowedNetworks []string `json:"allowedNetworks"`
	MaxLateMinutes  int      `json:"maxLateMinutes"`
	StartTime       string   `json:"startTime"` // format: "HH:mm"
	EndTime         string   `json:"endTime"`   // format: "HH:mm"
}

func AttendanceRuleMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		employeeIDStr := GetEmployeeID(c)
		companyProfileIDStr := GetCompanyProfileID(c)

		employeeID, err := uuid.Parse(employeeIDStr)
		if err != nil {
			log.Printf("[ERROR] AttendanceRuleMiddleware - invalid employee id: %v", err)
			c.JSON(http.StatusBadRequest, dto.Error{
				Message: "invalid employee id",
				Detail:  err.Error(),
			})
			c.Abort()
			return
		}

		companyProfileID, err := uuid.Parse(companyProfileIDStr)
		if err != nil {
			log.Printf("[ERROR] AttendanceRuleMiddleware - invalid company profile id: %v", err)
			c.JSON(http.StatusBadRequest, dto.Error{
				Message: "invalid company profile id",
				Detail:  err.Error(),
			})
			c.Abort()
			return
		}

		var req struct {
			Latitude  *float64 `json:"latitude"`
			Longitude *float64 `json:"longitude"`
			IpAddress string   `json:"ipAddress"`
		}

		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			log.Printf("[ERROR] AttendanceRuleMiddleware - read body: %v", err)
			c.JSON(http.StatusBadRequest, dto.Error{
				Message: "failed to read request body",
				Detail:  err.Error(),
			})
			c.Abort()
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		if err := json.Unmarshal(bodyBytes, &req); err != nil {
			log.Printf("[ERROR] AttendanceRuleMiddleware - invalid request payload: %v", err)
			c.JSON(http.StatusBadRequest, dto.Error{
				Message: "invalid request payload",
				Detail:  err.Error(),
			})
			c.Abort()
			return
		}

		if req.Latitude == nil || req.Longitude == nil {
			log.Printf("[ERROR] AttendanceRuleMiddleware - latitude and longitude are required")
			c.JSON(http.StatusBadRequest, dto.Error{
				Message: "latitude and longitude are required",
			})
			c.Abort()
			return
		}

		var empShift struct {
			ShiftID uuid.UUID
			Shift   struct {
				OfficeLatitude  *float64
				OfficeLongitude *float64
				RadiusMeters    int
				AllowedNetworks json.RawMessage
				StartTime       string
				EndTime         string
				MaxLateMinutes  int
			}
		}

		if err := db.Table("employee_shifts").
			Select("employee_shifts.shift_id, s.office_latitude, s.office_longitude, s.radius_meters, s.allowed_networks, s.start_time, s.end_time, s.max_late_minutes").
			Joins("JOIN shifts s ON s.id = employee_shifts.shift_id").
			Where("employee_shifts.employee_id = ? AND employee_shifts.company_profile_id = ? AND employee_shifts.is_active = TRUE",
				employeeID, companyProfileID).
			Scan(&empShift).Error; err != nil {
			c.JSON(http.StatusForbidden, dto.Error{Message: "no active shift found for employee"})
			c.Abort()
			return
		}

		var allowedNetworks []string
		if err := json.Unmarshal(empShift.Shift.AllowedNetworks, &allowedNetworks); err != nil {
			log.Printf("[ERROR] AttendanceRuleMiddleware - failed to parse allowed networks: %v", err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to parse allowed networks",
				Detail:  err.Error(),
			})
			c.Abort()
			return
		}

		if !isIPAllowed(req.IpAddress, allowedNetworks) {
			c.JSON(http.StatusForbidden, dto.Error{
				Message: fmt.Sprintf("IP %s not allowed", req.IpAddress),
			})
			c.Abort()
			return
		}

		if empShift.Shift.OfficeLatitude != nil && empShift.Shift.OfficeLongitude != nil {
			distance := utils.HaversineDistance(
				*empShift.Shift.OfficeLatitude, *empShift.Shift.OfficeLongitude,
				*req.Latitude, *req.Longitude,
			)
			if distance > float64(empShift.Shift.RadiusMeters) {
				log.Printf("[ERROR] AttendanceRuleMiddleware - outside allowed radius")
				c.JSON(http.StatusForbidden, dto.Error{
					Message: fmt.Sprintf("outside allowed radius (%.2fm)", distance),
				})
				c.Abort()
				return
			}
		}

		loc, _ := time.LoadLocation("Asia/Jakarta")
		now := time.Now().In(loc)

		startParsed, err := time.ParseInLocation("15:04", empShift.Shift.StartTime, loc)
		if err != nil {
			log.Printf("[ERROR] AttendanceRuleMiddleware - invalid start time format: %v", err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "invalid start time format",
				Detail:  err.Error(),
			})
			c.Abort()
			return
		}
		endParsed, err := time.ParseInLocation("15:04", empShift.Shift.EndTime, loc)
		if err != nil {
			log.Printf("[ERROR] AttendanceRuleMiddleware - invalid end time format: %v", err)
			c.JSON(http.StatusInternalServerError, dto.Error{
				Message: "invalid end time format",
				Detail:  err.Error(),
			})
			c.Abort()
			return
		}

		start := time.Date(now.Year(), now.Month(), now.Day(), startParsed.Hour(), startParsed.Minute(), 0, 0, loc)
		end := time.Date(now.Year(), now.Month(), now.Day(), endParsed.Hour(), endParsed.Minute(), 0, 0, loc)

		if now.Before(start.Add(-10*time.Minute)) || now.After(end.Add(10*time.Minute)) {
			log.Printf("[ERROR] AttendanceRuleMiddleware - attendance not allowed outside shift window")
			c.JSON(http.StatusForbidden, dto.Error{
				Message: "attendance not allowed outside shift window",
				Detail:  fmt.Sprintf("now: %s, start: %s, end: %s", now.Format("15:04"), start.Format("15:04"), end.Format("15:04")),
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func isIPAllowed(ip string, allowed []string) bool {
	userIP := net.ParseIP(ip)
	if userIP == nil {
		return false
	}

	for _, network := range allowed {
		if _, ipNet, err := net.ParseCIDR(network); err == nil {
			if ipNet.Contains(userIP) {
				return true
			}
		} else if ip == network {
			return true
		}
	}
	return false
}
