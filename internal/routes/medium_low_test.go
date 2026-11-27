package routes

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"humadify/config"

	"github.com/gin-gonic/gin"
)

func testRouter(t *testing.T, environment string) *gin.Engine {
	t.Helper()
	previous := config.Cfg
	config.Cfg.AllowedOrigins = []string{"http://localhost:5173"}
	config.Cfg.AppEnv = environment
	t.Cleanup(func() { config.Cfg = previous; gin.SetMode(gin.TestMode) })
	return SetupRouter(nil, nil)
}

func hasRoute(router *gin.Engine, method, path string) bool {
	for _, route := range router.Routes() {
		if route.Method == method && route.Path == path {
			return true
		}
	}
	return false
}

func TestSwaggerIsHiddenInProduction(t *testing.T) {
	if hasRoute(testRouter(t, "production"), http.MethodGet, "/swagger/*any") {
		t.Fatal("swagger is exposed in production")
	}
	if !hasRoute(testRouter(t, "development"), http.MethodGet, "/swagger/*any") {
		t.Fatal("swagger is missing in development")
	}
}

func TestNewRoutesExist(t *testing.T) {
	router := testRouter(t, "development")
	for _, path := range []string{"/api/refresh-token", "/api/reset-password"} {
		if !hasRoute(router, http.MethodPost, path) {
			t.Errorf("missing %s", path)
		}
	}
	if !hasRoute(router, http.MethodPut, "/api/work-leave/:employee_id/cancel/:work_leave_id") {
		t.Error("missing leave cancel route")
	}
}

func TestResetTokenIsNotLogged(t *testing.T) {
	var logs bytes.Buffer
	previous := gin.DefaultWriter
	gin.DefaultWriter = &logs
	t.Cleanup(func() { gin.DefaultWriter = previous })
	router := testRouter(t, "development")
	logs.Reset()

	request := httptest.NewRequest(http.MethodPost, "/api/reset-password/very-secret-token", strings.NewReader("{"))
	router.ServeHTTP(httptest.NewRecorder(), request)

	if !strings.Contains(logs.String(), "/api/reset-password") || strings.Contains(logs.String(), "very-secret-token") {
		t.Fatalf("log = %q", logs.String())
	}
}
