package dto

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type OAuthLoginRequest struct {
	Token string `json:"token" binding:"required"`
}

type VerifyOTPRequest struct {
	OTP string `json:"otp" binding:"required,len=6"`
}

type CompleteProfileRequest struct {
	Name        string `json:"name" binding:"required"`
	PhoneNumber string `json:"phoneNumber" binding:"required"`
	CompanyName string `json:"companyName" binding:"required"`
}

type AuthResponse struct {
	AccessToken  string      `json:"accessToken"`
	RefreshToken string      `json:"refreshToken"`
	OtpRequest   bool        `json:"otpRequest"`
	NeedsProfile bool        `json:"needsProfile"`
	UserInfo     UserInfo    `json:"userInfo"`
	CompanyInfo  CompanyInfo `json:"companyInfo"`
}

type UserInfo struct {
	ID         string           `json:"id"`
	EmployeeID string           `json:"employeeId"`
	Name       string           `json:"name"`
	Email      string           `json:"email"`
	Role       string           `json:"role"`
	Permission []PermissionInfo `json:"permission"`
	Verified   bool             `json:"verified"`
}

type CompanyInfo struct {
	ID            string `json:"id"`
	IsActive      bool   `json:"isActive"`
	IsTrial       bool   `json:"isTrial"`
	CompanyName   string `json:"companyName"`
	EmployeeCount int    `json:"employeeCount"`
	StartDate     string `json:"startDate"`
	EndDate       string `json:"endDate"`
	PackageName   string `json:"packageName"`
}

type ResendOTPResponse struct {
	Message string `json:"message"`
}
