package handlers

import (
	"errors"
	"log"
	"net/http"

	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"humadify/internal/utils"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CompleteProfileHandler struct {
	CompleteProfileService services.CompleteProfileServiceInterface
	Enforcer               *casbin.SyncedEnforcer
}

func NewCompleteProfileHandler(
	completeProfileService services.CompleteProfileServiceInterface,
	enforcer *casbin.SyncedEnforcer,
) *CompleteProfileHandler {
	return &CompleteProfileHandler{
		CompleteProfileService: completeProfileService,
		Enforcer:               enforcer,
	}
}

// CompleteProfileHandler godoc
// @ID CompleteProfileHandler
// @Summary Complete user profile
// @Description Completes the authenticated user's profile.
// @Tags Complete-Profile
// @Security BearerToken
// @Accept json
// @Produce json
// @Param user_id path string true "User ID"
// @Param payload body dto.CompleteProfileRequest true "Complete Profile Request"
// @Success 200 {object} dto.AuthResponse "Profile completed successfully"
// @Failure 400 {object} dto.Error "Invalid request"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 403 {object} dto.Error "Cannot update another user's profile"
// @Failure 409 {object} dto.Error "Profile already completed"
// @Failure 500 {object} dto.Error "Failed to complete profile"
// @Router /api/complete-profile/{user_id} [post]
func (h *CompleteProfileHandler) CompleteProfileHandler(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user id",
			Detail:  publicDetail(err),
		})
		return
	}

	authenticatedUserID, err := uuid.Parse(middleware.GetUserID(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.Error{Message: "invalid authentication context"})
		return
	}
	if authenticatedUserID != userID {
		c.JSON(http.StatusForbidden, dto.Error{
			Message: "you cannot complete another user's profile",
		})
		return
	}

	var request dto.CompleteProfileRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request",
			Detail:  publicDetail(err),
		})
		return
	}

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	response, err := h.CompleteProfileService.CompleteProfile(
		c.Request.Context(),
		userID,
		request,
		h.Enforcer,
		ipAddress,
	)
	if err != nil {
		switch {
		case errors.Is(err, utils.ErrCompanyNameTaken):
			c.JSON(http.StatusConflict, dto.Error{Message: utils.ErrCompanyNameTaken.Error()})
		case errors.Is(err, services.ErrProfileAlreadyCompleted):
			c.JSON(http.StatusConflict, dto.Error{Message: services.ErrProfileAlreadyCompleted.Error()})
		case errors.Is(err, gorm.ErrRecordNotFound):
			c.JSON(http.StatusNotFound, dto.Error{Message: "user not found"})
		default:
			log.Printf("[ERROR] failed to complete profile for user %s: %v", userID, err)
			c.JSON(http.StatusInternalServerError, dto.Error{Message: "failed to complete profile"})
		}
		return
	}

	c.JSON(http.StatusOK, response)
}
