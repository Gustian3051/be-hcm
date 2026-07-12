package utils

import (
	"fmt"
	"humadify/internal/models"
	"log"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/oschwald/geoip2-golang"
)

func HaversineDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000
	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}

func IsWithinRadius(lat1, lon1 float64, shift *models.AttendanceRule) bool {
	if shift.OfficeLatitude == nil || shift.OfficeLongitude == nil {
		return true
	}
	distance := HaversineDistance(lat1, lon1, *shift.OfficeLatitude, *shift.OfficeLongitude)
	return distance <= float64(shift.RadiusMeters)
}

// ========================
func IsIPAllowed(ip string, allowed []string) bool {
	for _, cidr := range allowed {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			if ip == cidr {
				return true
			}
		} else {
			parsedIP := net.ParseIP(ip)
			if parsedIP != nil && network.Contains(parsedIP) {
				return true
			}
		}
	}
	return false
}

// =========================
func ParseShiftTime(t string) (int, int, error) {
	parts := strings.Split(t, ":")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid time format: %s", t)
	}

	hour, err := strconv.Atoi(parts[0])
	if err != nil || hour < 0 || hour > 23 {
		return 0, 0, fmt.Errorf("invalid hour: %s", parts[0])
	}

	minute, err := strconv.Atoi(parts[1])
	if err != nil || minute < 0 || minute > 59 {
		return 0, 0, fmt.Errorf("invalid minute: %s", parts[1])
	}

	return hour, minute, nil
}

// =========================================================

type LocationData struct {
	IP        string  `json:"ip"`
	Country   string  `json:"country"`
	Region    string  `json:"region"`
	City      string  `json:"city"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

var geoDB *geoip2.Reader

func InitGeoIP(dbPath string) error {
	var err error
	geoDB, err = geoip2.Open(dbPath)
	if err != nil {
		return fmt.Errorf("failed to open GeoLite2 DB: %w", err)
	}
	log.Printf("[INFO] GeoLite2 database loaded from %s", dbPath)
	return nil
}

func CloseGeoIP() {
	if geoDB != nil {
		geoDB.Close()
	}
}

func GetIPAddress(r *http.Request) string {
	ip := r.Header.Get("X-Forwarded-For")
	if ip == "" {
		ip = r.Header.Get("X-Real-IP")
	}
	if ip == "" {
		ip, _, _ = net.SplitHostPort(r.RemoteAddr)
	}
	if strings.Contains(ip, ",") {
		ip = strings.TrimSpace(strings.Split(ip, ",")[0])
	}
	return ip
}

func GetLocationByIP(ip string) (*LocationData, error) {
	if geoDB == nil {
		return nil, fmt.Errorf("geoip database not initialized")
	}

	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return nil, fmt.Errorf("invalid ip address")
	}

	record, err := geoDB.City(parsedIP)
	if err != nil {
		return nil, fmt.Errorf("failed to lookup ip: %w", err)
	}

	loc := &LocationData{
		IP:        ip,
		Country:   record.Country.Names["en"],
		Region:    "",
		City:      record.City.Names["en"],
		Latitude:  record.Location.Latitude,
		Longitude: record.Location.Longitude,
	}

	if len(record.Subdivisions) > 0 {
		loc.Region = record.Subdivisions[0].Names["en"]
	}

	return loc, nil
}
