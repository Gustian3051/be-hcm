package routes

import (
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func DepartmentRoutes(r *gin.RouterGroup, enforcer *casbin.SyncedEnforcer, db *gorm.DB) {

	departmentService := services.NewDepartmentService(db)
	departmentHandler := handlers.NewDepartmentHandler(departmentService)

	department := r.Group("/department")
	department.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		department.GET(
			"/data",
			WithPermission("department-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			departmentHandler.DataDepartmentHandler,
		)
		department.POST(
			"/create",
			WithPermission("department-management", "create"),
			middleware.CasbinMiddleware(enforcer),
			departmentHandler.CreateDepartmentHandler,
		)
		department.PUT(
			"/update/:department_id",
			WithPermission("department-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			departmentHandler.UpdateDepartmentHandler,
		)
		department.DELETE(
			"/delete/:department_id",
			WithPermission("department-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
			departmentHandler.DeleteDepartmentHandler,
		)
	}

}
