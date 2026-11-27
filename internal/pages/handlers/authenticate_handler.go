package handlers

import (
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"net/http"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthHandler struct {
	AuthService services.AuthServiceInterface
	Enforcer    *casbin.SyncedEnforcer
}

func NewAuthHandler(authService services.AuthServiceInterface, enforcer *casbin.SyncedEnforcer) *AuthHandler {
	return &AuthHandler{
		AuthService: authService,
		Enforcer:    enforcer,
	}
}

// OAuthLoginHandler godoc
// @ID OAuthLoginHandler
// @Summary OAuth Login (Firebase)
// @Description Authenticate user via Firebase OAuth token and return access credentials.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.OAuthLoginRequest true "OAuth Login Request"
// @Success 200 {object} dto.AuthResponse "Successfully authenticated user"
// @Failure 400 {object} dto.Error "Invalid request payload"
// @Failure 401 {object} dto.Error "Invalid or expired Firebase token"
// @Failure 500 {object} dto.Error "Internal server error while processing login"
// @Router /api/oauth [post]
func (h *AuthHandler) OAuthLoginHandler(c *gin.Context) {
	var req dto.OAuthLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] OAuth Login | Payload tidak valid: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "Payload permintaan tidak valid",
			Detail:  publicDetail(err),
		})
		return
	}

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	// Verifikasi token Firebase
	token, err := h.AuthService.VerifyFirebaseIDToken(req.Token)
	if err != nil {
		log.Printf("[ERROR] OAuth Login | Token Firebase tidak valid atau kadaluarsa \nIP: %s \nAlasan: %v",
			ipAddress, err)
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "Token Firebase tidak valid atau kadaluarsa",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.AuthService.HandleOAuth(req.Token, ipAddress)
	if err != nil {
		log.Printf("[ERROR] OAuth Login | Gagal memproses login\nUID: %s \nIP: %s \nAlasan: %v",
			token.UID, ipAddress, err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "Gagal memproses login",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] OAuth Login | Berhasil login \nUID: %s \nIP: %s", token.UID, ipAddress)
	c.JSON(http.StatusOK, resp)
}

// LoginManualHandler godoc
// @ID LoginManualHandler
// @Summary Manual Login
// @Description Authenticate user manually using email and password.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Manual Login Request"
// @Success 200 {object} dto.AuthResponse "Successfully authenticated user"
// @Failure 400 {object} dto.Error "Invalid request payload"
// @Failure 401 {object} dto.Error "Unauthorized, invalid email or password"
// @Failure 500 {object} dto.Error "Internal server error while processing login"
// @Router /api/login [post]
func (h *AuthHandler) LoginManualHandler(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] Login Manual | Payload permintaan tidak valid: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "Payload permintaan tidak valid",
			Detail:  publicDetail(err),
		})
		return
	}

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	resp, err := h.AuthService.LoginManual(req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] Login Manual | Gagal memproses permintaan login \nEmail: %s \nIP: %s \nAlasan: %v", req.Email, ipAddress, err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "Gagal memproses permintaan login",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] Login Manual | Pengguna dengan email %s berhasil login \nIP: %s", req.Email, ipAddress)
	c.JSON(http.StatusOK, resp)
}

// VerifyOTPHandler godoc
// @ID VerifyOTPHandler
// @Summary Verify OTP
// @Description Validate and verify a user's account using the OTP code sent to their email or phone.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param user_id path string true "User ID (UUID)"
// @Param request body dto.VerifyOTPRequest true "Verify OTP Request"
// @Success 200 {object} dto.AuthResponse "OTP verified successfully"
// @Failure 400 {object} dto.Error "Invalid user ID or request payload"
// @Failure 401 {object} dto.Error "Unauthorized, invalid or expired OTP"
// @Failure 500 {object} dto.Error "Internal server error while verifying OTP"
// @Router /api/verify-otp/{user_id} [post]
func (h *AuthHandler) VerifyOTPHandler(c *gin.Context) {
	userIDParam := c.Param("user_id")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		log.Printf("[ERROR] Verify OTP | user id: %s tidak valid \nAlasan: %v", userIDParam, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user id",
			Detail:  publicDetail(err),
		})
		return
	}

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	var req dto.VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] Verify OTP | Payload permintaan tidak valid \nuser id: %s \nAlasan: %v", userID, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  publicDetail(err),
		})
		return
	}

	resp, err := h.AuthService.VerifyOTP(userID, req.OTP, ipAddress)
	if err != nil {
		log.Printf("[ERROR] Verify OTP | Gagal memverifikasi OTP \nuser id: %s \nIP: %s \nAlasan: %v", userID, ipAddress, err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "unauthorized, invalid or expired OTP",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] VerifyOTP | OTP berhasil diverifikasi \nuser id: %s \nIP: %s)", userID, ipAddress)
	c.JSON(http.StatusOK, resp)
}

// ResendOTPHandler godoc
// @ID ResendOTPHandler
// @Summary Resend OTP
// @Description Resend a new OTP code for user verification (used when the previous code expired or wasn't received).
// @Tags Authentication
// @Accept json
// @Produce json
// @Param user_id path string true "User ID (UUID)"
// @Success 200 {object} dto.ResendOTPResponse "OTP resent successfully"
// @Failure 400 {object} dto.Error "Invalid user ID"
// @Failure 500 {object} dto.Error "Internal server error while resending OTP"
// @Router /api/resend-otp/{user_id} [post]
func (h *AuthHandler) ResendOTPHandler(c *gin.Context) {
	userIDParam := c.Param("user_id")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		log.Printf("[ERROR] Resend OTP | user id: %s tidak valid \nAlasan: %v", userIDParam, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "user id tidak valid",
			Detail:  publicDetail(err),
		})
		return
	}

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	resp, err := h.AuthService.ResendOTP(userID, ipAddress)
	if err != nil {
		log.Printf("[ERROR] Resend OTP | Gagal mengirim ulang OTP \nuser id: %s \nIP: %s \nAlasan: %v", userID, ipAddress, err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "gagal mengirim ulang OTP",
			Detail:  publicDetail(err),
		})
		return
	}

	log.Printf("[INFO] Resend OTP - OTP berhasil dikirim ulang \nuser id: %s \nIP: %s", userID, ipAddress)
	c.JSON(http.StatusOK, dto.ResendOTPResponse{
		Message: resp.Message,
	})
}

// LogoutHandler godoc
// @ID LogoutHandler
// @Summary Logout user
// @Description Invalidate the user's current session token to log them out securely.
// @Tags Authentication
// @Security BearerToken
// @Accept json
// @Produce json
// @Success 200 {object} dto.Success "Logout successful"
// @Failure 401 {object} dto.Error "Unauthorized — missing or invalid authorization header"
// @Failure 500 {object} dto.Error "Internal server error during logout process"
// @Router /api/logout [post]
func (h *AuthHandler) LogoutHandler(c *gin.Context) {
	token := middleware.GetAccessToken(c)
	if token == "" {
		c.JSON(http.StatusUnauthorized, dto.Error{Message: "unauthorized"})
		return
	}

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	var body struct {
		RefreshToken string `json:"refreshToken"`
	}
	if err := c.ShouldBindJSON(&body); err == nil && body.RefreshToken != "" {
		if err := h.AuthService.RevokeRefreshToken(c.Request.Context(), body.RefreshToken); err != nil {
			log.Printf("[ERROR] revoke refresh token: %v", err)
			c.JSON(http.StatusInternalServerError, dto.Error{Message: "logout failed"})
			return
		}
	}

	if err := h.AuthService.Logout(c.Request.Context(), token, ipAddress); err != nil {
		log.Printf("[ERROR] logout failed: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{Message: "logout failed"})
		return
	}

	c.JSON(http.StatusOK, dto.Success{Message: "logout successful"})
}
