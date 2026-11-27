package routes

import (
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AttendanceRuleRoutes(r *gin.RouterGroup, enforcer *casbin.SyncedEnforcer, db *gorm.DB) {
	attendanceRuleService := services.NewAttendanceRuleService(db)
	attendanceRuleHandler := handlers.NewAttendanceRuleHandler(attendanceRuleService)

	attendaceRule := r.Group("/attendance-rule")
	attendaceRule.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		// attendance rule
		attendaceRule.GET(
			"/data",
			WithPermission("shift-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			attendanceRuleHandler.GetAttendanceRuleHandler,
		)
		attendaceRule.POST(
			"/create",
			WithPermission("shift-management", "create"),
			middleware.CasbinMiddleware(enforcer),
			attendanceRuleHandler.CreateAttendanceRuleHandler,
		)
		attendaceRule.PUT(
			"/update/:attendance_rule_id",
			WithPermission("shift-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			attendanceRuleHandler.UpdateAttendanceRuleHandler,
		)
		attendaceRule.DELETE(
			"/delete/:attendance_rule_id",
			WithPermission("shift-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
			attendanceRuleHandler.DeleteAttendanceRuleHandler,
		)
	}

}
