package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// LimitRequestBody stops reading a request body after limit bytes.
func LimitRequestBody(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		c.Next()
	}
}
