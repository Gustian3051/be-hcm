package routes

import (
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func JobVacancyRoutes(r *gin.RouterGroup, enforcer *casbin.SyncedEnforcer, db *gorm.DB) {
	jobVacancyService := services.NewJobVacancyManagementService(db)
	jobVacancyHandler := handlers.NewJobVacancyManagementHandler(jobVacancyService)

	jobVacancy := r.Group("/job-vacancy")
	jobVacancy.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		jobVacancy.GET(
			"/data",
			WithPermission("job-vacancy-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			jobVacancyHandler.DataJobVacancyHandler,
		)
		jobVacancy.GET(
			"/data/:job_vacancy_id",
			WithPermission("job-vacancy-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			jobVacancyHandler.DetailJobVacancyHandler,
		)
		jobVacancy.POST(
			"/create",
			WithPermission("job-vacancy-management", "create"),
			middleware.CasbinMiddleware(enforcer),
			jobVacancyHandler.CreateJobVacancyHandler,
		)
		jobVacancy.PUT(
			"/update/:job_vacancy_id",
			WithPermission("job-vacancy-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			jobVacancyHandler.UpdateJobVacancyHandler,
		)
		jobVacancy.DELETE(
			"/delete/:job_vacancy_id",
			WithPermission("job-vacancy-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
			jobVacancyHandler.DeleteJobVacancyHandler,
		)
	}
}
