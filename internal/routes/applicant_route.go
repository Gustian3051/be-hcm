package routes

import (
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ApplicantRoutes(r *gin.RouterGroup, enforcer *casbin.SyncedEnforcer, db *gorm.DB) {
	applicantManagementService := services.NewApplicantManagementService(db, enforcer)
	applicantManagementHandler := handlers.NewApplicantManagementHandler(applicantManagementService)

	applicantManagement := r.Group("/applicant-management")
	applicantManagement.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		applicantManagement.GET(
			"/data",
			WithPermission("applicant-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			applicantManagementHandler.DataApplicantHandler,
		)
		applicantManagement.GET(
			"/detail/:applicant_id",
			WithPermission("applicant-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			applicantManagementHandler.DetailApplicantHandler,
		)
		applicantManagement.PUT(
			"/approved/:applicant_id",
			WithPermission("applicant-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			applicantManagementHandler.UpdateApplicantStatusHandler,
		)
	}
}
