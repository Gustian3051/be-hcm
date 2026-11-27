package routes

import (
	"time"

	"humadify/config"
	"humadify/database"
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AuthenticationRoutes(r *gin.RouterGroup, enforcer *casbin.SyncedEnforcer, db *gorm.DB) {

	permissionForUser := services.NewRoleAndPermissionService(db, enforcer)
	companyInfoForUser := services.NewCompanyProfileService(db, &config.Cfg)

	authService := services.NewAuthService(permissionForUser, companyInfoForUser, database.RedisClient, database.FirebaseAuthClient, db)
	authHandler := handlers.NewAuthHandler(authService, enforcer)

	passwordService := services.NewForgotPasswordService(db, database.RedisClient)
	passwordHandler := handlers.NewForgotPasswordHandler(passwordService)

	completeProfileService := services.NewCompleteProfileService(db, database.RedisClient)
	completeProfileHandler := handlers.NewCompleteProfileHandler(completeProfileService, enforcer)

	// Each unauthenticated route has its own per-IP counter.
	limit := middleware.RateLimitByIP(config.Cfg.PublicRateLimit, time.Minute)

	r.POST(
		"/refresh-token",
		limit,
		authHandler.RefreshTokenHandler,
	)
	r.POST(
		"/oauth",
		limit,
		authHandler.OAuthLoginHandler,
	)
	r.POST(
		"/login",
		limit,
		authHandler.LoginManualHandler,
	)
	r.POST(
		"/verify-otp/:user_id",
		limit,
		authHandler.VerifyOTPHandler,
	)
	r.POST(
		"/resend-otp/:user_id",
		limit,
		authHandler.ResendOTPHandler,
	)
	r.POST(
		"/forgot-password",
		limit,
		passwordHandler.ForgotPasswordHandler,
	)
	r.POST(
		"/verify-otp-forgot-password/:user_id",
		limit,
		passwordHandler.VerifyOTPForgotPasswordHandler,
	)
	r.POST(
		"/resend-otp-forgot-password/:user_id",
		limit,
		passwordHandler.ResendOTPForgotPasswordHandler,
	)
	r.POST(
		"/reset-password/:token",
		limit,
		passwordHandler.ResetPasswordHandler,
	)
	r.POST(
		"/reset-password",
		limit,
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
		authHandler.LogoutHandler,
	)
}
