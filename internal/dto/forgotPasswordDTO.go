package dto

import "github.com/google/uuid"

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email" example:"jono@example.com"`
}

type VerifyOTPPasswordResponse struct {
	Message    string `json:"message" example:"OTP verified successfully"`
	ResetToken string `json:"resetToken" example:"jwt-token-for-reset-password"`
}

type ForgotPasswordResponse struct {
	UserID  uuid.UUID `json:"userId" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	Message string    `json:"message" example:"OTP has been sent to your email"`
}

type ResetPasswordRequest struct {
	Token           string `json:"token,omitempty"`
	NewPassword     string `json:"newPassword" binding:"required,min=8" example:"password"`
	ConfirmPassword string `json:"confirmPassword" binding:"required,min=8" example:"password"`
}

type ResetPasswordResponse struct {
	Message string `json:"message" example:"OTP has been sent to your email"`
}
