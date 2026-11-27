package handlers

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"humadify/internal/dto"
	"humadify/internal/pages/services"
	"humadify/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type rateLimitedForgotPasswordService struct {
	services.ForgotPasswordServiceInterface
}

func (rateLimitedForgotPasswordService) RequestForgotPassword(context.Context, dto.ForgotPasswordRequest, string) (*dto.ForgotPasswordResponse, error) {
	return nil, fmt.Errorf("send reset OTP: %w", utils.ErrOTPRateLimited)
}

func (rateLimitedForgotPasswordService) VerifyOTPPassword(context.Context, dto.VerifyOTPRequest, uuid.UUID, string) (*dto.VerifyOTPPasswordResponse, error) {
	return nil, utils.ErrOTPRateLimited
}

func (rateLimitedForgotPasswordService) ResendOTPPassword(context.Context, uuid.UUID, string) (*dto.ResendOTPResponse, error) {
	return nil, fmt.Errorf("resend reset OTP: %w", utils.ErrOTPRateLimited)
}

func TestForgotPasswordHandlersReturn429WhenRateLimited(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewForgotPasswordHandler(rateLimitedForgotPasswordService{})

	router := gin.New()
	router.POST("/forgot-password", handler.ForgotPasswordHandler)
	router.POST("/verify/:user_id", handler.VerifyOTPForgotPasswordHandler)
	router.POST("/resend/:user_id", handler.ResendOTPForgotPasswordHandler)

	userID := uuid.NewString()
	tests := map[string]struct{ path, body string }{
		"request": {"/forgot-password", `{"email":"user@example.com"}`},
		"verify":  {"/verify/" + userID, `{"otp":"123456"}`},
		"resend":  {"/resend/" + userID, ""},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(test.body))
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()

			router.ServeHTTP(response, request)

			if response.Code != http.StatusTooManyRequests {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusTooManyRequests)
			}
		})
	}
}
