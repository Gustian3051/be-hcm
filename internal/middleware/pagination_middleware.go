package middleware

import (
	"strconv"

	"humadify/internal/utils"

	"github.com/gin-gonic/gin"
)

// Pagination reads the optional limit and offset query parameters.
func Pagination() gin.HandlerFunc {
	return func(c *gin.Context) {
		if limit, err := strconv.Atoi(c.Query("limit")); err == nil && limit > 0 {
			offset, _ := strconv.Atoi(c.Query("offset"))
			c.Request = c.Request.WithContext(utils.WithPage(c.Request.Context(), limit, offset))
		}
		c.Next()
	}
}
