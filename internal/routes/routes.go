package routes

import (
	"net/http"
	"time"

	"humadify/config"
	_ "humadify/docs"
	"humadify/internal/dto"

	"github.com/casbin/casbin/v2"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

func WithPermission(object, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("obj", object)
		c.Set("act", action)
		c.Next()
	}
}

func SetupRouter(db *gorm.DB, enforcer *casbin.Enforcer) *gin.Engine {
	if config.Cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	_ = router.SetTrustedProxies(nil)
	router.Use(cors.New(cors.Config{
		AllowOrigins:     config.Cfg.AllowedOrigins,
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Public-Request"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, dto.Success{Message: "API is healthy"})
	})
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api")
	LandingPageRoutes(api, db)
	AuthenticationRoutes(api, enforcer, db)
	PositionRoutes(api, enforcer, db)
	DepartmentRoutes(api, enforcer, db)
	RoleAndPermissionRoutes(api, enforcer, db)
	AttendanceRuleRoutes(api, enforcer, db)
	AssignShiftRoutes(api, enforcer, db)
	ShiftRoutes(api, enforcer, db)
	EmployeeRoutes(api, enforcer, db)
	WorkLeaveRoutes(api, enforcer, db)
	AttendanceRoutes(api, enforcer, db)
	WorkPlanAndTaskRoutes(api, enforcer, db)
	JobVacancyRoutes(api, enforcer, db)
	ApplicantRoutes(api, enforcer, db)
	CompanyProfileRoutes(api, enforcer, db)

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, dto.Error{Message: "route not found"})
	})
	return router
}
