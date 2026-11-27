package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"humadify/database"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func TestRateLimitByIP(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	previous := database.RedisClient
	database.RedisClient = client
	t.Cleanup(func() { database.RedisClient = previous; _ = client.Close() })

	gin.SetMode(gin.TestMode)
	router := gin.New()
	if err := router.SetTrustedProxies(nil); err != nil {
		t.Fatal(err)
	}
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }
	limit := RateLimitByIP(2, time.Minute)
	router.POST("/login", limit, ok)
	router.POST("/other", limit, ok)

	call := func(path, address, forwarded string) int {
		request := httptest.NewRequest(http.MethodPost, path, nil)
		request.RemoteAddr = address + ":1234"
		request.Header.Set("X-Forwarded-For", forwarded)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response.Code
	}
	expect := func(got, want int) {
		t.Helper()
		if got != want {
			t.Fatalf("status = %d, want %d", got, want)
		}
	}

	expect(call("/login", "10.0.0.1", "1.1.1.1"), http.StatusOK)
	expect(call("/login", "10.0.0.1", "2.2.2.2"), http.StatusOK)
	// Spoofed forwarding headers must not reset the limit.
	expect(call("/login", "10.0.0.1", "3.3.3.3"), http.StatusTooManyRequests)
	expect(call("/login", "10.0.0.2", ""), http.StatusOK)
	expect(call("/other", "10.0.0.1", ""), http.StatusOK)

	server.FastForward(time.Minute + time.Second)
	expect(call("/login", "10.0.0.1", ""), http.StatusOK)
}
