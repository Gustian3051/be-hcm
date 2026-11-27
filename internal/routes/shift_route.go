package routes

import (
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ShiftRoutes(r *gin.RouterGroup, enforcer *casbin.SyncedEnforcer, db *gorm.DB) {
	shiftService := services.NewShiftService(db)
	shiftHandler := handlers.NewShiftHandler(shiftService)

	shift := r.Group("/shift")
	shift.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		shift.GET(
			"/work-days",
			WithPermission("shift-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			shiftHandler.GetWorkDaysHandler,
		)
		shift.GET(
			"/data",
			WithPermission("shift-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			shiftHandler.DataShiftHandler,
		)
		shift.POST(
			"/create",
			WithPermission("shift-management", "create"),
			middleware.CasbinMiddleware(enforcer),
			shiftHandler.CreateShiftHandler,
		)
		shift.DELETE(
			"/delete/:shift_id",
			WithPermission("shift-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
			shiftHandler.DeleteShiftHandler,
		)

		// rolling shift rule
		shift.GET(
			"/rolling-shift-rules/data",
			WithPermission("shift-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			shiftHandler.GetRollingShiftRulesHandler,
		)
		shift.POST(
			"/rolling-shift-rules/create",
			WithPermission("shift-management", "create"),
			middleware.CasbinMiddleware(enforcer),
			shiftHandler.CreateRollingShiftRuleHandler,
		)
		shift.PUT(
			"/rolling-shift-rules/update/:rule_id",
			WithPermission("shift-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			shiftHandler.UpdateRollingShiftRuleHandler,
		)
		shift.DELETE(
			"/rolling-shift-rules/delete/:rule_id",
			WithPermission("shift-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
			shiftHandler.DeleteRollingShiftRuleHandler,
		)
	}

}
