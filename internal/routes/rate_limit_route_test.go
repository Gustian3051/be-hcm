package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"humadify/config"
	"humadify/database"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func TestPublicPostRoutesAreRateLimited(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	previousRedis, previousConfig := database.RedisClient, config.Cfg
	database.RedisClient = client
	config.Cfg.AllowedOrigins = []string{"http://localhost:5173"}
	config.Cfg.PublicRateLimit = 1
	t.Cleanup(func() { database.RedisClient, config.Cfg = previousRedis, previousConfig; _ = client.Close() })

	gin.SetMode(gin.TestMode)
	router := SetupRouter(nil, nil)

	paths := []string{
		"/api/oauth",
		"/api/login",
		"/api/verify-otp/x",
		"/api/resend-otp/x",
		"/api/forgot-password",
		"/api/verify-otp-forgot-password/x",
		"/api/resend-otp-forgot-password/x",
		"/api/reset-password/x",
		"/api/landing-page/create-applicant/x/y",
	}
	call := func(path string) int {
		// An invalid body is rejected before any service is reached.
		request := httptest.NewRequest(http.MethodPost, path, strings.NewReader("{"))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response.Code
	}
	for _, path := range paths {
		if first := call(path); first == http.StatusTooManyRequests {
			t.Errorf("%s: first request was limited", path)
		}
		if second := call(path); second != http.StatusTooManyRequests {
			t.Errorf("%s: second status = %d, want 429", path, second)
		}
	}
}
