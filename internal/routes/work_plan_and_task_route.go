package routes

import (
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func WorkPlanAndTaskRoutes(r *gin.RouterGroup, enforcer *casbin.SyncedEnforcer, db *gorm.DB) {
	workPlanAndTaskService := services.NewWorkPlanAndWorkTaskService(db)
	workPlanAndTaskHandler := handlers.NewWorkPlanAndWorkTaskHandler(workPlanAndTaskService)

	workPlan := r.Group("/work-plan")
	workPlan.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		workPlan.GET(
			"/data",
			WithPermission("work-plan", "read"),
			middleware.CasbinMiddleware(enforcer),
			workPlanAndTaskHandler.DataWorkPlanHandler,
		)
		workPlan.GET(
			"/details/:work_plan_id",
			WithPermission("work-plan", "read"),
			middleware.CasbinMiddleware(enforcer),
			workPlanAndTaskHandler.DetailWorkPlanHandler,
		)
		workPlan.POST(
			"/create",
			WithPermission("work-plan", "create"),
			middleware.CasbinMiddleware(enforcer),
			workPlanAndTaskHandler.CreateWorkPlanHandler,
		)
		workPlan.PUT(
			"/update/:work_plan_id",
			WithPermission("work-plan", "update"),
			middleware.CasbinMiddleware(enforcer),
			workPlanAndTaskHandler.UpdateWorkPlanHandler,
		)
		workPlan.DELETE(
			"/delete/:work_plan_id",
			WithPermission("work-plan", "delete"),
			middleware.CasbinMiddleware(enforcer),
			workPlanAndTaskHandler.DeleteWorkPlanHandler,
		)
	}

	workTask := r.Group("/task")
	workTask.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		workTask.GET(
			"/data/:work_plan_id",
			WithPermission("work-plan", "read"),
			middleware.CasbinMiddleware(enforcer),
			workPlanAndTaskHandler.DataWorkTasksHandler,
		)
		workTask.GET(
			"/details/:work_plan_id/:task_id",
			WithPermission("work-plan", "read"),
			middleware.CasbinMiddleware(enforcer),
			workPlanAndTaskHandler.DetailWorkTaskHandler,
		)
		workTask.POST(
			"/create/:work_plan_id",
			WithPermission("work-plan", "create"),
			middleware.CasbinMiddleware(enforcer),
			workPlanAndTaskHandler.CreateWorkTaskHandler,
		)
		workTask.PUT(
			"/update/:work_plan_id/:task_id",
			WithPermission("work-plan", "update"),
			middleware.CasbinMiddleware(enforcer),
			workPlanAndTaskHandler.UpdateWorkTaskHandler,
		)
		workTask.DELETE(
			"/delete/:work_plan_id/:task_id",
			WithPermission("work-plan", "delete"),
			middleware.CasbinMiddleware(enforcer),
			workPlanAndTaskHandler.DeleteWorkTaskHandler,
		)
	}

}
