package dto

// shift
type ShiftRequest struct {
	ShiftName      string   `json:"shiftName" validate:"required"`
	WorkDayIDs     []string `json:"workDayIds" validate:"required,min=1,dive,uuid"`
	DateStart      string   `json:"dateStart" validate:"required,datetime=2006-01-02"`
	DateEnd        string   `json:"dateEnd" validate:"required,datetime=2006-01-02"`
	ShiftStartTime string   `json:"shiftStartTime" validate:"required,datetime=15:04"`
	ShiftEndTime   string   `json:"shiftEndTime" validate:"required,datetime=15:04"`
	IsNightShift   bool     `json:"isNightShift"`
	IsActive       bool     `json:"isActive"`
}

type WorkDaySimple struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type WorkDayData struct {
	Count int             `json:"count"`
	Data  []WorkDaySimple `json:"data"`
}

type ShiftInfo struct {
	ID             string          `json:"id"`
	ShiftName      string          `json:"shiftName"`
	WorkDays       []WorkDaySimple `json:"workDays"`
	DateStart      string          `json:"dateStart"`
	DateEnd        string          `json:"dateEnd"`
	ShiftStartTime string          `json:"shiftStartTime"`
	ShiftEndTime   string          `json:"shiftEndTime"`

	IsNightShift bool `json:"isNightShift"`
	IsActive     bool `json:"isActive"`
}

type DataShift struct {
	Count int         `json:"count"`
	Data  []ShiftInfo `json:"data"`
}
