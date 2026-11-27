package routes

import (
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AssignShiftRoutes(r *gin.RouterGroup, enforcer *casbin.SyncedEnforcer, db *gorm.DB) {
	assignShiftService := services.NewAssignShiftService(db)
	assignShiftHandler := handlers.NewAssignShiftHandler(assignShiftService)

	assignShift := r.Group("/shift")
	assignShift.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		assignShift.POST(
			"/assign-shift",
			WithPermission("shift-management", "create"),
			middleware.CasbinMiddleware(enforcer),
			assignShiftHandler.AssignShiftToEmployeesHandler,
		)
		assignShift.POST(
			"/switch-shift",
			WithPermission("shift-management", "create"),
			middleware.CasbinMiddleware(enforcer),
			assignShiftHandler.SwitchShiftForEmployeesHandler,
		)
		assignShift.POST(
			"/remove-employees",
			WithPermission("shift-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
			assignShiftHandler.RemoveEmployeeFromShiftHandler,
		)
		assignShift.GET(
			"/assignments",
			WithPermission("shift-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			assignShiftHandler.GetAllShiftAssignmentsHandler,
		)
		// Deprecated typo kept temporarily for backward compatibility.
		assignShift.GET(
			"/assigments",
			WithPermission("shift-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			assignShiftHandler.GetAllShiftAssignmentsHandler,
		)
	}

}
