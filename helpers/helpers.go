package helpers

import (
	"fmt"
	"humadify/internal/dto"
	"humadify/internal/models"
	"net"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"gorm.io/datatypes"
)

func ParseFlexibleDate(dateStr string) (*time.Time, error) {
	if dateStr == "" {
		return nil, nil
	}

	layouts := []string{
		time.RFC3339,       // 2025-12-08T00:00:00.000Z
		"2006-01-02",       // 2025-12-08
		"2006-01-02 15:04", // optional
	}

	var t time.Time
	var err error

	for _, layout := range layouts {
		t, err = time.Parse(layout, dateStr)
		if err == nil {
			return &t, nil
		}
	}

	return nil, err
}

func NormalizeStringSlice(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		t := strings.TrimSpace(s)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

func SafeString(fn func() string) string {
	return fn()
}

func SafeBool(fn func() bool) bool {
	return fn()
}

func ToPureTime(t time.Time) time.Time {
	return time.Date(1, 1, 1, t.Hour(), t.Minute(), 0, 0, time.UTC)
}

func ParseHHMM(s string) (time.Time, error) {
	t, err := time.Parse("15:04", s)
	if err != nil {
		return time.Time{}, err
	}

	now := time.Now()
	return time.Date(
		now.Year(), now.Month(), now.Day(),
		t.Hour(), t.Minute(), 0, 0, now.Location(),
	), nil
}

func DateFormat(t time.Time) string {
	month := []string{
		"Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember",
	}

	day := t.Day()
	monthName := month[t.Month()-1]
	year := t.Year()

	return fmt.Sprintf("%d %s %d", day, monthName, year)
}

func ToTitleCase(s string) string {
	return cases.Title(language.Indonesian).String(strings.ToLower(strings.TrimSpace(s)))
}

func DerefString(ptr *string) string {
	if ptr != nil {
		return *ptr
	}
	return ""
}

func SafeTimeString(t *time.Time) string {
	if t == nil {
		return "-"
	}
	return t.Format("15:04:05")
}

func SafeStringPtr(s *string) string {
	if s == nil {
		return "-"
	}
	return *s
}

func FormatRupiah(f *float64) string {
	if f == nil {
		return "Rp. 0"
	}
	return fmt.Sprintf("Rp. %.0f", *f)
}

func Capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func StrPtr(s string) *string {
	return &s
}

func FloatPtr(v float64) *float64 {
	return &v
}

func SafeFloat64(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}

func IsIPAllowed(ip string, allowed []string) bool {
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

func JsonPtr(b []byte) *datatypes.JSON {
	j := datatypes.JSON(b)
	return &j
}

func ExtractPermissionNames(perms []models.Permission) []string {
	result := make([]string, 0, len(perms))
	for _, p := range perms {
		result = append(result, p.Name)
	}
	return result
}

func ParseExcelDateToTime(value string) (time.Time, error) {
	// kasus: 45123 → Excel date serial
	if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
		t, err := excelize.ExcelDateToTime(floatVal, false)
		if err != nil {
			return time.Time{}, err
		}
		return t, nil
	}

	// format yang diminta template: dd/mm/yyyy
	if t, err := time.Parse("02/01/2006", value); err == nil {
		return t, nil
	}

	// kasus: "2024-12-20"
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, err
	}

	return t, nil
}

func CombineDateWithTime(date time.Time, timeStr string) (time.Time, error) {
	parsed, err := time.Parse("15:04", timeStr)
	if err != nil {
		return time.Time{}, err
	}

	return time.Date(
		date.Year(),
		date.Month(),
		date.Day(),
		parsed.Hour(),
		parsed.Minute(),
		0,
		0,
		date.Location(),
	), nil
}

func IsValidHHMM(s string) bool {
	_, err := time.Parse("15:04", s)
	return err == nil
}

func CombineDateWithHHMM(date time.Time, hhmm string, loc *time.Location) (time.Time, error) {
	parts := strings.Split(hhmm, ":")
	if len(parts) != 2 {
		return time.Time{}, fmt.Errorf("invalid HH:MM format")
	}

	hour, err1 := strconv.Atoi(parts[0])
	min, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return time.Time{}, fmt.Errorf("invalid HH:MM numbers")
	}

	return time.Date(
		date.Year(), date.Month(), date.Day(),
		hour, min, 0, 0,
		loc,
	), nil
}

func UuidToString(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
}

func StringOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func DeptOrDefault(d *dto.DepartmentPayload) dto.DepartmentPayload {
	if d != nil {
		return *d
	}
	return dto.DepartmentPayload{}
}

func RoleOrDefault(r *dto.RolePermissionPayload) dto.RolePermissionPayload {
	if r != nil {
		return *r
	}
	return dto.RolePermissionPayload{}
}

func PositionOrDefault(p *dto.PositionInfo) dto.PositionInfo {
	if p != nil {
		return *p
	}
	return dto.PositionInfo{}
}

func ShiftInfoOrDefault(s *dto.ShiftInfo) dto.ShiftInfo {
	if s != nil {
		return *s
	}
	return dto.ShiftInfo{}
}

func IsValidImage(filename string) bool {
	ext := strings.ToLower(path.Ext(filename))
	return ext == ".png" || ext == ".jpg" || ext == ".jpeg"
}
