package routes

import (
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AttendanceRoutes(r *gin.RouterGroup, enforcer *casbin.SyncedEnforcer, db *gorm.DB) {
	attendanceManagementService := services.NewAttendanceManagementService(db)
	attendanceManagementHandler := handlers.NewAttendanceManagementHandler(attendanceManagementService)

	attendanceService := services.NewAttendanceService(db, &services.ShiftService{})
	attendanceHandler := handlers.NewAttendanceHandler(attendanceService)

	attendance := r.Group("/attendance")
	attendance.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		// ATTENDANCE MANAGEMENT
		attendance.GET(
			"/data",
			WithPermission("attendance-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			attendanceManagementHandler.DataAttendanceHandler,
		)
		// ATTENDANCE
		attendance.POST(
			"/check-in",
			WithPermission("attendance", "create"),
			middleware.CasbinMiddleware(enforcer),
			attendanceHandler.CheckInHandler,
		)
		attendance.POST(
			"/check-out",
			WithPermission("attendance", "create"),
			middleware.CasbinMiddleware(enforcer),
			attendanceHandler.CheckOutHandler,
		)
		attendance.GET(
			"/:employee_id/history",
			WithPermission("attendance", "read"),
			middleware.CasbinMiddleware(enforcer),
			attendanceHandler.HistoryAttendanceHandler,
		)
		attendance.GET(
			"/shift/active",
			WithPermission("attendance", "read"),
			middleware.CasbinMiddleware(enforcer),
			attendanceHandler.GetEmployeeActiveShiftHandler,
		)
	}

}
