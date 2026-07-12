package routes

import (
	"humadify/config"
	"humadify/database"
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AuthenticationRoutes(r *gin.RouterGroup, enforcer *casbin.Enforcer, db *gorm.DB) {

	permissionForUser := services.NewRoleAndPermissionService(db, enforcer)
	companyInfoForUser := services.NewCompanyProfileService(db, &config.Cfg)

	authService := services.NewAuthService(permissionForUser, companyInfoForUser, database.RedisClient, database.FirebaseAuthClient, db)
	authHandler := handlers.NewAuthHandler(authService, enforcer)

	passwordService := services.NewForgotPasswordService(db, database.RedisClient)
	passwordHandler := handlers.NewForgotPasswordHandler(passwordService)

	completeProfileService := services.NewCompleteProfileService(db, database.RedisClient)
	completeProfileHandler := handlers.NewCompleteProfileHandler(completeProfileService, enforcer)

	r.POST(
		"/oauth",
		authHandler.OAuthLoginHandler,
	)
	r.POST(
		"/login",
		authHandler.LoginManualHandler,
	)
	r.POST(
		"/verify-otp/:user_id",
		authHandler.VerifyOTPHandler,
	)
	r.POST(
		"/resend-otp/:user_id",
		authHandler.ResendOTPHandler,
	)
	r.POST(
		"/forgot-password",
		passwordHandler.ForgotPasswordHandler,
	)
	r.POST(
		"/verify-otp-forgot-password/:user_id",
		passwordHandler.VerifyOTPForgotPasswordHandler,
	)
	r.POST(
		"/resend-otp-forgot-password/:user_id",
		passwordHandler.ResendOTPForgotPasswordHandler,
	)
	r.POST(
		"/reset-password/:token",
		passwordHandler.ResetPasswordHandler,
	)

	completeProfile := r.Group("/complete-profile")
	completeProfile.Use(middleware.JwtAuthMiddleware())
	{
		completeProfile.POST(
			"/:user_id",
			completeProfileHandler.CompleteProfileHandler,
		)

	}
	r.POST(
		"/logout",
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
		authHandler.LogoutHandler,
	)
}
