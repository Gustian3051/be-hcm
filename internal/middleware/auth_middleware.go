package middleware

import (
	"net/http"
	"strings"

	"humadify/database"
	"humadify/internal/dto"
	"humadify/internal/utils"

	"github.com/gin-gonic/gin"
)

func JwtAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Error{
				Message: "invalid or missing authorization header",
			})
			return
		}

		claims, err := utils.ValidateJWT(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Error{
				Message: "invalid or expired token",
			})
			return
		}

		if database.RedisClient == nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, dto.Error{
				Message: "authentication service unavailable",
			})
			return
		}

		exists, err := database.RedisClient.Exists(c.Request.Context(), "blacklist:"+claims.ID).Result()
		if err != nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, dto.Error{
				Message: "authentication service unavailable",
			})
			return
		}
		if exists > 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Error{
				Message: "token has been revoked",
			})
			return
		}

		revoked, err := utils.IsSessionRevoked(c.Request.Context(), database.RedisClient, claims.UserID, claims.IssuedAt.Time)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, dto.Error{
				Message: "authentication service unavailable",
			})
			return
		}
		if revoked {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Error{
				Message: "token has been revoked",
			})
			return
		}

		c.Set(CtxUserIDKey, claims.UserID)
		c.Set(CtxEmployeeIDKey, claims.EmployeeID)
		c.Set(CtxCompanyProfileIDKey, claims.CompanyProfileID)
		c.Set(CtxRoleIDKey, claims.RoleID)
		c.Set(CtxRoleKey, claims.Role)
		c.Set("jti", claims.ID)
		c.Set("access_token", tokenString)

		c.Next()
	}
}

func bearerToken(header string) (string, bool) {
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", false
	}
	return parts[1], true
}
