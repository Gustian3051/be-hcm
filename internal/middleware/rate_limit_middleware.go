package middleware

import (
	"errors"
	"log"
	"net/http"
	"time"

	"humadify/database"
	"humadify/internal/dto"
	"humadify/internal/utils"

	"github.com/gin-gonic/gin"
)

// RateLimitByIP allows limit requests per client IP and route within window.
// A limit of zero or less disables it. The client IP honours only the trusted
// proxies configured on the router.
func RateLimitByIP(limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if limit <= 0 {
			c.Next()
			return
		}

		key := "rate-limit:ip:" + c.FullPath() + ":" + c.ClientIP()
		err := utils.ConsumeLimit(c.Request.Context(), database.RedisClient, key, limit, window)
		if errors.Is(err, utils.ErrOTPRateLimited) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, dto.Error{Message: utils.ErrOTPRateLimited.Error()})
			return
		}
		if err != nil {
			log.Printf("[ERROR] rate limit: %v", err)
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, dto.Error{Message: "service temporarily unavailable"})
			return
		}

		c.Next()
	}
}
