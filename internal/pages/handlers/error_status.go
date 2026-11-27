package handlers

import (
	"errors"
	"net/http"

	"humadify/internal/dto"
	"humadify/internal/pages/services"
	"humadify/internal/utils"

	"github.com/gin-gonic/gin"
)

// respondKnownError writes the response for errors that have their own status and
// reports whether it did.
func respondKnownError(c *gin.Context, err error) bool {
	var status int
	switch {
	case errors.Is(err, utils.ErrOTPRateLimited):
		status = http.StatusTooManyRequests
	case errors.Is(err, services.ErrInvalidLoginChallenge), errors.Is(err, services.ErrInvalidCredentials), errors.Is(err, services.ErrInvalidRefreshToken):
		status = http.StatusUnauthorized
	case errors.Is(err, services.ErrPrivilegeEscalation), errors.Is(err, services.ErrProtectedRole):
		status = http.StatusForbidden
	case errors.Is(err, services.ErrRoleInUse), errors.Is(err, services.ErrLeaveNotPending), errors.Is(err, services.ErrLeaveOverlap), errors.Is(err, services.ErrApplicantProcessed), errors.Is(err, utils.ErrCompanyNameTaken):
		status = http.StatusConflict
	case errors.Is(err, utils.ErrInvalidUpload), errors.Is(err, services.ErrLocationRequired), errors.Is(err, services.ErrLeaveQuotaExceeded), errors.Is(err, services.ErrInvalidApproval), errors.Is(err, services.ErrInvalidInput):
		status = http.StatusBadRequest
	case errors.Is(err, services.ErrOutsideOffice), errors.Is(err, services.ErrPlanAccessDenied):
		status = http.StatusForbidden
	case errors.Is(err, services.ErrVacancyClosed):
		status = http.StatusNotFound
	default:
		return false
	}
	c.JSON(status, dto.Error{Message: err.Error()})
	return true
}
