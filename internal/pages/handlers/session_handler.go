package handlers

import (
	"log"
	"net/http"

	"humadify/internal/dto"

	"github.com/gin-gonic/gin"
)

type refreshTokenRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

// RefreshTokenHandler godoc
// @Summary Refresh the session
// @Tags Authentication
// @Accept json
// @Produce json
// @Success 200 {object} dto.AuthResponse
// @Failure 401 {object} dto.Error
// @Router /api/refresh-token [post]
func (h *AuthHandler) RefreshTokenHandler(c *gin.Context) {
	var req refreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{Message: "invalid request payload"})
		return
	}

	response, err := h.AuthService.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		log.Printf("[ERROR] refresh token: %v", err)
		if respondKnownError(c, err) {
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Error{Message: "failed to refresh token"})
		return
	}
	c.JSON(http.StatusOK, response)
}
