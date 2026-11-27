package middleware

import (
	"fmt"
	"log"
	"net/http"

	"humadify/internal/dto"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
)

func CasbinMiddleware(enforcer *casbin.SyncedEnforcer) gin.HandlerFunc {
	return func(c *gin.Context) {
		if enforcer == nil {
			log.Printf("[ERROR] casbin enforcer is not initialized")
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, dto.Error{
				Message: "authorization service unavailable",
			})
			return
		}

		userID := GetUserID(c)
		companyProfileID := GetCompanyProfileID(c)
		roleID := GetRoleID(c)
		employeeID := GetEmployeeID(c)
		if userID == "" || companyProfileID == "" || roleID == "" || employeeID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Error{
				Message: "invalid authentication context",
			})
			return
		}

		object := c.GetString("obj")
		action := c.GetString("act")
		if object == "" || action == "" {
			log.Printf("[ERROR] permission metadata is missing: object=%q action=%q", object, action)
			c.AbortWithStatusJSON(http.StatusInternalServerError, dto.Error{
				Message: "permission configuration error",
			})
			return
		}

		subject := fmt.Sprintf("user:%s", userID)
		domain := fmt.Sprintf("company:%s", companyProfileID)
		allowed, err := enforcer.Enforce(subject, domain, object, action)
		if err != nil {
			log.Printf("[ERROR] casbin enforce failed: %v", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to evaluate permission",
			})
			return
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.Error{
				Message: "forbidden",
				Detail:  "user is not allowed to perform this action",
			})
			return
		}

		c.Next()
	}
}
