package routes

import (
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func PositionRoutes(r *gin.RouterGroup, enforcer *casbin.SyncedEnforcer, db *gorm.DB) {

	positionService := services.NewPositionService(db)
	positionHandler := handlers.NewPositionHandler(positionService)

	position := r.Group("/position")
	position.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		position.GET(
			"/data",
			WithPermission("position-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			positionHandler.DataPositions,
		)
		position.POST(
			"/create",
			WithPermission("position-management", "create"),
			middleware.CasbinMiddleware(enforcer),
			positionHandler.CreatePosition,
		)
		position.PUT(
			"/update/:position_id",
			WithPermission("position-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			positionHandler.UpdatePosition,
		)
		position.DELETE(
			"/delete/:position_id",
			WithPermission("position-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
			positionHandler.DeletePosition,
		)
	}

}
