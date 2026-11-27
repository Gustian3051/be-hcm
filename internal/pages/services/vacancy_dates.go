package services

import (
	"fmt"
	"time"

	"humadify/helpers"
)

func dateText(value time.Time) string { return helpers.DateFormat(value) }

// vacancyDate reads a date or timestamp. A date without time is a local day, and
// as closing date it lasts until the end of that day.
func vacancyDate(value string, endOfDay bool) (time.Time, error) {
	if moment, err := time.Parse(time.RFC3339, value); err == nil {
		return moment, nil
	}
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.Time{}, fmt.Errorf("load timezone: %w", err)
	}
	if moment, err := time.ParseInLocation("2006-01-02 15:04", value, location); err == nil {
		return moment, nil
	}
	day, err := time.ParseInLocation("2006-01-02", value, location)
	if err != nil {
		return time.Time{}, invalidInput("invalid date %q", value)
	}
	if endOfDay {
		return day.AddDate(0, 0, 1).Add(-time.Second), nil
	}
	return day, nil
}

func vacancyDates(published, closed string) (time.Time, time.Time, error) {
	from, err := vacancyDate(published, false)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	until, err := vacancyDate(closed, true)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if !until.After(from) {
		return time.Time{}, time.Time{}, invalidInput("closedDate must be after publishedDate")
	}
	return from, until, nil
}
