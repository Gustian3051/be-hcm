package routes

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"humadify/config"
	_ "humadify/docs"
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/utils"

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

func SetupRouter(db *gorm.DB, enforcer *casbin.SyncedEnforcer) *gin.Engine {
	if config.Cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.LoggerWithFormatter(redactingLogFormat), gin.Recovery())
	router.Use(middleware.Pagination())
	router.Use(middleware.LimitRequestBody(utils.MaxRequestBytes))
	if err := router.SetTrustedProxies(config.Cfg.TrustedProxies); err != nil {
		// A bad list must not make every forwarding header trusted.
		log.Printf("[ERROR] invalid TRUSTED_PROXIES: %v", err)
		_ = router.SetTrustedProxies(nil)
	}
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
	if config.Cfg.AppEnv != "production" {
		router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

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

// redactingLogFormat keeps secrets that travel in a path out of the access log.
func redactingLogFormat(p gin.LogFormatterParams) string {
	path := p.Path
	if strings.HasPrefix(path, "/api/reset-password/") {
		path = "/api/reset-password/[redacted]"
	}
	return fmt.Sprintf("[GIN] %s | %3d | %13v | %15s | %-7s %q %s\n",
		p.TimeStamp.Format("2006/01/02 - 15:04:05"), p.StatusCode, p.Latency, p.ClientIP, p.Method, path, p.ErrorMessage)
}
