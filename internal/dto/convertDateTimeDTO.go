package dto

import (
	"fmt"
	"strings"
	"time"
)

type DateOnly time.Time
type DateAndTime time.Time

func (d *DateOnly) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), "\"")
	if s == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", s) // format YYYY-MM-DD
	if err != nil {
		return err
	}
	*d = DateOnly(t)
	return nil
}

func (d DateOnly) MarshalJSON() ([]byte, error) {
	t := time.Time(d)
	return []byte(fmt.Sprintf("\"%s\"", t.Format("2006-01-02"))), nil
}

func (d DateOnly) ToTime() time.Time {
	return time.Time(d)
}

func (d *DateAndTime) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), "\"")
	if s == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02 15:04:05", s) // format YYYY-MM-DD HH:MM:SS
	if err != nil {
		return err
	}
	*d = DateAndTime(t)
	return nil
}

func (d DateAndTime) MarshalJSON() ([]byte, error) {
	t := time.Time(d)
	return []byte(fmt.Sprintf("\"%s\"", t.Format("2006-01-02 15:04:05"))), nil
}

func (d DateAndTime) ToTime() time.Time {
	return time.Time(d)
}
