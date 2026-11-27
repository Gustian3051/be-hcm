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

func WorkLeaveRoutes(r *gin.RouterGroup, enforcer *casbin.SyncedEnforcer, db *gorm.DB) {
	workLeaveService := services.NewWorkLeaveService(db, &config.Cfg)
	workLeaveHandler := handlers.NewWorkLeaveHandler(workLeaveService)

	workLeaveManagementService := services.NewWorkLeaveManagementService(db, &config.Cfg)
	workLeaveManagementHandler := handlers.NewWorkLeaveManagementHandler(workLeaveManagementService)

	workLeaveManagement := r.Group("/work-leave-management")
	workLeaveManagement.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		workLeaveManagement.GET(
			"/data",
			WithPermission("work-leave-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			workLeaveManagementHandler.DataWorkLeavesHandler,
		)
		workLeaveManagement.PUT(
			"/approved/:work_leave_id",
			WithPermission("work-leave-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			workLeaveManagementHandler.ApproveOrRejectWorkLeaveHandler,
		)
		workLeaveManagement.GET(
			"/detail/:work_leave_id",
			WithPermission("work-leave-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			workLeaveManagementHandler.DetailWorkLeaveHandler,
		)
	}

	workLeave := r.Group("/work-leave")
	workLeave.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		workLeave.GET(
			"/leave-balance/:employee_id",
			WithPermission("work-leave", "read"),
			middleware.CasbinMiddleware(enforcer),
			workLeaveHandler.DataLeaveTicketEmployeeHandler,
		)
		workLeave.GET(
			"/history/:employee_id",
			WithPermission("work-leave", "read"),
			middleware.CasbinMiddleware(enforcer),
			workLeaveHandler.HistoryWorkLeaveEmployeeHandler,
		)
		workLeave.POST(
			"/:employee_id/create",
			WithPermission("work-leave", "create"),
			middleware.CasbinMiddleware(enforcer),
			workLeaveHandler.CreateWorkLeaveHandler,
		)
		// The requester withdraws, so the same permission as creating applies.
		workLeave.PUT(
			"/:employee_id/cancel/:work_leave_id",
			WithPermission("work-leave", "create"),
			middleware.CasbinMiddleware(enforcer),
			workLeaveHandler.CancelWorkLeaveHandler,
		)
	}

}
