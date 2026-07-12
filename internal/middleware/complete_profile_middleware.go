package middleware

import (
	"errors"
	"log"
	"net/http"
	"time"

	"humadify/database"
	"humadify/internal/dto"
	"humadify/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const profileCacheTTL = time.Hour

func CheckProfileMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		if userID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Error{
				Message: "unauthorized",
				Detail:  "user id not found in token",
			})
			return
		}

		if database.RedisClient == nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, dto.Error{
				Message: "profile service unavailable",
			})
			return
		}

		ctx := c.Request.Context()
		cacheKey := "user_profile_complete:" + userID
		cached, err := database.RedisClient.Get(ctx, cacheKey).Result()
		switch {
		case err == nil && cached == "true":
			c.Next()
			return
		case err == nil && cached == "false":
			abortIncompleteProfile(c)
			return
		case err != nil && !errors.Is(err, redis.Nil):
			log.Printf("[ERROR] failed to read profile cache: %v", err)
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, dto.Error{
				Message: "profile service unavailable",
			})
			return
		}

		var user models.User
		if err := db.Select("id", "needs_profile").First(&user, "id = ?", userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Error{
					Message: "user not found",
				})
				return
			}

			log.Printf("[ERROR] failed to check profile status: %v", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, dto.Error{
				Message: "failed to check profile status",
			})
			return
		}

		isComplete := !user.NeedsProfile
		cacheValue := "false"
		if isComplete {
			cacheValue = "true"
		}
		if err := database.RedisClient.Set(ctx, cacheKey, cacheValue, profileCacheTTL).Err(); err != nil {
			log.Printf("[WARN] failed to cache profile status: %v", err)
		}

		if !isComplete {
			abortIncompleteProfile(c)
			return
		}

		c.Next()
	}
}

func abortIncompleteProfile(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusForbidden, dto.Error{
		Message: "complete your profile first",
		Detail:  "profile not complete",
	})
}
