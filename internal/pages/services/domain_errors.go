package services

import "errors"

var (
	ErrVacancyClosed    = errors.New("job vacancy is not open")
	ErrLeaveNotPending  = errors.New("leave request has already been processed")
	ErrLeaveOverlap     = errors.New("leave dates overlap an existing request")
	ErrLocationRequired = errors.New("latitude and longitude are required")
	ErrOutsideOffice    = errors.New("you are outside the office area")
	ErrPlanAccessDenied = errors.New("you do not have access to this work plan")

	ErrApplicantProcessed = errors.New("applicant has already been processed")
	ErrInvalidApproval    = errors.New("invalid approval")
)
