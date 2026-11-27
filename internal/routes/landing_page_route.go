package routes

import (
	"time"

	"humadify/config"
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func LandingPageRoutes(r *gin.RouterGroup, db *gorm.DB) {
	landingPageService := services.NewApplicantService(db)
	landingPageHandler := handlers.NewApplicantHandler(landingPageService)

	landingPage := r.Group("/landing-page")
	{
		landingPage.GET(
			"/data-job-vacancy",
			landingPageHandler.DataJobVacancyHandler,
		)
		landingPage.GET(
			"/detail-job-vacancy/:job_vacancy_id",
			landingPageHandler.DetailJobVacancyHandler,
		)
		landingPage.POST(
			"/create-applicant/:company_profile_id/:job_vacancy_id",
			middleware.RateLimitByIP(config.Cfg.PublicRateLimit, time.Minute),
			landingPageHandler.CreateApplicantHandler,
		)
	}
}
