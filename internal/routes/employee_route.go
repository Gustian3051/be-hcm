package routes

import (
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func EmployeeRoutes(r *gin.RouterGroup, enforcer *casbin.SyncedEnforcer, db *gorm.DB) {

	employeeManagementService := services.NewEmployeeManagementService(db, enforcer)
	employeeManagementHandler := handlers.NewEmployeeManagementHandler(employeeManagementService)

	employeeProfileService := services.NewEmployeeProfileService(db)
	employeeProfileHandler := handlers.NewEmployeeProfileHandler(employeeProfileService)

	employeeProfile := r.Group("/employee-profile")
	employeeProfile.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		employeeProfile.GET(
			"/data",
			employeeProfileHandler.DataEmployeeProfileHandler,
		)
		employeeProfile.PUT(
			"/update",
			employeeProfileHandler.UpdateEmployeeProfileHandler,
		)
	}

	employee := r.Group("/employee-management")
	employee.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		employee.GET(
			"/data",
			WithPermission("employee-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			employeeManagementHandler.DataEmployeesHandler,
		)
		employee.GET(
			"/template",
			WithPermission("employee-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			employeeManagementHandler.GenerateEmployeeTemplateHandler,
		)
		employee.POST(
			"/import",
			WithPermission("employee-management", "create"),
			middleware.CasbinMiddleware(enforcer),
			employeeManagementHandler.ImportEmployeesHandler,
		)
		employee.GET(
			"/export",
			WithPermission("employee-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			employeeManagementHandler.ExportEmployeesHandler,
		)
		employee.GET(
			"/detail/:employee_id",
			WithPermission("employee-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			employeeManagementHandler.DetailEmployeeHandler,
		)
		employee.POST(
			"/create",
			WithPermission("employee-management", "create"),
			middleware.CasbinMiddleware(enforcer),
			employeeManagementHandler.CreateEmployeeHandler,
		)
		employee.PUT(
			"/update/:employee_id",
			WithPermission("employee-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			employeeManagementHandler.UpdateEmployeeHandler,
		)
		employee.DELETE(
			"/delete/:employee_id",
			WithPermission("employee-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
			employeeManagementHandler.DeleteEmployeeHandler,
		)

	}

}
