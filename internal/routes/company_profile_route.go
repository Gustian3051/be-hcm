package routes

import (
	"humadify/config"
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CompanyProfileRoutes(r *gin.RouterGroup, enforcer *casbin.SyncedEnforcer, db *gorm.DB) {
	companyProfileService := services.NewCompanyProfileService(db, &config.Cfg)
	companyProfileHandler := handlers.NewCompanyProfileHandler(companyProfileService)

	companyProfile := r.Group("/company-profile")
	companyProfile.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		companyProfile.GET(
			"/data",
			WithPermission("company-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			companyProfileHandler.DataCompanyProfileHandler,
		)
		companyProfile.PUT(
			"/update/general-information",
			WithPermission("company-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			companyProfileHandler.GeneralInformationHandler,
		)
		companyProfile.PUT(
			"/update/company-information",
			WithPermission("company-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			companyProfileHandler.CompanyInformationHandler,
		)
		companyProfile.PUT(
			"/update/company-owner",
			WithPermission("company-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			companyProfileHandler.OwnerInformationHandler,
		)
		companyProfile.GET(
			"/data/document",
			WithPermission("company-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			companyProfileHandler.DataFilesCompanyHandler,
		)
		companyProfile.POST(
			"/create-document",
			WithPermission("company-management", "create"),
			middleware.CasbinMiddleware(enforcer),
			companyProfileHandler.UploadCompanyDocumentHandler,
		)
		companyProfile.DELETE(
			"/document/:file_id",
			WithPermission("company-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
			companyProfileHandler.DeleteCompanyDocumentHandler,
		)
	}

}
