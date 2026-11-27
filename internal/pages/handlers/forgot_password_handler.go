package handlers

import (
	"errors"
	"log"
	"net/http"

	"humadify/internal/dto"
	"humadify/internal/pages/services"
	"humadify/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ForgotPasswordHandler struct {
	ForgotPasswordService services.ForgotPasswordServiceInterface
}

func NewForgotPasswordHandler(forgotPasswordService services.ForgotPasswordServiceInterface) *ForgotPasswordHandler {
	return &ForgotPasswordHandler{ForgotPasswordService: forgotPasswordService}
}

// ForgotPasswordHandler godoc
// @ID ForgotPasswordHandler
// @Tags Authentication
// @Summary Request forgot password OTP
// @Description Sends an OTP to the user's email to start the forgot password process
// @Accept json
// @Produce json
// @Param payload body dto.ForgotPasswordRequest true "Forgot Password Request"
// @Success 200 {object} dto.ForgotPasswordResponse "OTP sent successfully"
// @Failure 400 {object} dto.Error "Invalid request"
// @Failure 500 {object} dto.Error "Failed to send OTP"
// @Router /api/forgot-password [post]
func (h *ForgotPasswordHandler) ForgotPasswordHandler(c *gin.Context) {
	var req dto.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid request payload"})
		return
	}

	response, err := h.ForgotPasswordService.RequestForgotPassword(c.Request.Context(), req, requestIPAddress(c))
	if err != nil {
		log.Printf("[ERROR] forgot password request failed: %v", err)
		if respondRateLimited(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{Message: "failed to send password reset OTP"})
		return
	}
	c.JSON(http.StatusOK, response)
}

// VerifyOTPForgotPasswordHandler godoc
// @ID VerifyOTPForgotPasswordHandler
// @Tags Authentication
// @Summary Verify OTP for forgot password
// @Description Verifies the OTP sent to the user's email for password reset
// @Accept json
// @Produce json
// @Param user_id path string true "User ID"
// @Param payload body dto.VerifyOTPRequest true "Verify OTP Request"
// @Success 200 {object} dto.VerifyOTPPasswordResponse "OTP verified successfully"
// @Failure 400 {object} dto.Error "Invalid request or user ID"
// @Failure 401 {object} dto.Error "Invalid OTP"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/verify-otp-forgot-password/{user_id} [post]
func (h *ForgotPasswordHandler) VerifyOTPForgotPasswordHandler(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid user id"})
		return
	}

	var req dto.VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid request payload"})
		return
	}

	response, err := h.ForgotPasswordService.VerifyOTPPassword(c.Request.Context(), req, userID, requestIPAddress(c))
	if err != nil {
		log.Printf("[ERROR] verify reset OTP failed for user %s: %v", userID, err)
		if respondRateLimited(c, err) {
			return
		}
		status := http.StatusInternalServerError
		message := "failed to verify OTP"
		if errors.Is(err, services.ErrInvalidOTP) {
			status = http.StatusUnauthorized
			message = "invalid or expired OTP"
		}
		c.JSON(status, dto.Error{Message: message})
		return
	}
	c.JSON(http.StatusOK, response)
}

// ResendOTPForgotPasswordHandler godoc
// @ID ResendOTPForgotPasswordHandler
// @Tags Authentication
// @Summary Resend OTP for forgot password
// @Description Resends a new OTP to the user's email for password reset
// @Accept json
// @Produce json
// @Param user_id path string true "User ID"
// @Success 200 {object} dto.ResendOTPResponse "OTP resent successfully"
// @Failure 400 {object} dto.Error "Invalid user ID"
// @Failure 500 {object} dto.Error "Failed to resend OTP"
// @Router /api/resend-otp-forgot-password/{user_id} [post]
func (h *ForgotPasswordHandler) ResendOTPForgotPasswordHandler(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid user id"})
		return
	}

	response, err := h.ForgotPasswordService.ResendOTPPassword(c.Request.Context(), userID, requestIPAddress(c))
	if err != nil {
		log.Printf("[ERROR] resend reset OTP failed for user %s: %v", userID, err)
		if respondRateLimited(c, err) {
			return
		}
		if errors.Is(err, services.ErrInvalidOTP) {
			c.JSON(http.StatusUnauthorized, dto.Error{Message: "invalid or expired reset session"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{Message: "failed to resend OTP"})
		return
	}
	c.JSON(http.StatusOK, response)
}

// ResetPasswordHandler godoc
// @ID ResetPasswordHandler
// @Tags Authentication
// @Summary Reset user password
// @Description Resets the user's password using a valid token after OTP verification
// @Accept json
// @Produce json
// @Param token path string true "Reset Token"
// @Param payload body dto.ResetPasswordRequest true "Reset Password Request"
// @Success 200 {object} dto.ResetPasswordResponse "Password reset successfully"
// @Failure 400 {object} dto.Error "Invalid request"
// @Failure 500 {object} dto.Error "Failed to reset password"
// @Router /api/reset-password/{token} [post]
func (h *ForgotPasswordHandler) ResetPasswordHandler(c *gin.Context) {
	var req dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid request payload"})
		return
	}

	token := c.Param("token")
	if token == "" {
		token = req.Token
	}
	response, err := h.ForgotPasswordService.ResetPassword(c.Request.Context(), token, req, requestIPAddress(c))
	if err != nil {
		log.Printf("[ERROR] reset password failed: %v", err)
		status := http.StatusInternalServerError
		message := "failed to reset password"
		if errors.Is(err, services.ErrInvalidResetToken) || errors.Is(err, services.ErrPasswordsMismatch) {
			status = http.StatusBadRequest
			message = "invalid reset request"
		}
		c.JSON(status, dto.Error{Message: message})
		return
	}
	c.JSON(http.StatusOK, response)
}

func respondRateLimited(c *gin.Context, err error) bool {
	if !errors.Is(err, utils.ErrOTPRateLimited) {
		return false
	}
	c.JSON(http.StatusTooManyRequests, dto.Error{Message: "too many attempts, try again later"})
	return true
}

func requestIPAddress(c *gin.Context) string {
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		return "unknown"
	}
	return ipAddress
}
