package routes

import (
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RoleAndPermissionRoutes(r *gin.RouterGroup, enforcer *casbin.SyncedEnforcer, db *gorm.DB) {

	roleAndPermissionService := services.NewRoleAndPermissionService(db, enforcer)
	roleAndPermissionHandler := handlers.NewRoleAndPermissionHandler(roleAndPermissionService)

	roleAndPermission := r.Group("/role-permission")
	roleAndPermission.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		roleAndPermission.GET(
			"/data/permission",
			WithPermission("role-permission-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			roleAndPermissionHandler.DataPermissionsHandler,
		)
		roleAndPermission.GET(
			"/data",
			WithPermission("role-permission-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			roleAndPermissionHandler.DataRoleAndPermissionHandler,
		)
		roleAndPermission.GET(
			"/detail/:role_id",
			WithPermission("role-permission-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			roleAndPermissionHandler.DetailRoleAndPermissionHandler,
		)
		roleAndPermission.POST(
			"/create",
			WithPermission("role-permission-management", "create"),
			middleware.CasbinMiddleware(enforcer),
			roleAndPermissionHandler.CreateRoleAndPermissionHandler,
		)
		roleAndPermission.PUT(
			"/update/:role_id",
			WithPermission("role-permission-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			roleAndPermissionHandler.UpdateRoleAndPermissionHandler,
		)
		roleAndPermission.DELETE(
			"/delete/:role_id",
			WithPermission("role-permission-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
			roleAndPermissionHandler.DeleteRoleAndPermissionHandler,
		)
	}

}
