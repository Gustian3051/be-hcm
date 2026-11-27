package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"humadify/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type failingAuthService struct {
	services.AuthServiceInterface
	err error
}

func (s failingAuthService) LoginManual(dto.LoginRequest, string) (*dto.AuthResponse, error) {
	return nil, s.err
}

func (s failingAuthService) VerifyOTP(uuid.UUID, string, string) (*dto.AuthResponse, error) {
	return nil, s.err
}

func (s failingAuthService) ResendOTP(uuid.UUID, string) (*dto.ResendOTPResponse, error) {
	return nil, s.err
}

type failingRoleService struct {
	services.RolePermissionServiceInterface
	err error
}

func (s failingRoleService) DeleteRoleWithPermission(uuid.UUID, uuid.UUID, uuid.UUID, string) error {
	return s.err
}

type failingEmployeeService struct {
	services.EmployeeManagementServiceInterface
	err error
}

func (s failingEmployeeService) DeleteEmployee(uuid.UUID, uuid.UUID, uuid.UUID, string) error {
	return s.err
}

func perform(handler gin.HandlerFunc, route, path, body string) int {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST(route, func(c *gin.Context) {
		c.Set(middleware.CtxUserIDKey, uuid.NewString())
		c.Set(middleware.CtxCompanyProfileIDKey, uuid.NewString())
	}, handler)
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response.Code
}

func TestAuthHandlersStatusCodes(t *testing.T) {
	id := uuid.NewString()
	limited := NewAuthHandler(failingAuthService{err: utils.ErrOTPRateLimited}, nil)
	expired := NewAuthHandler(failingAuthService{err: services.ErrInvalidLoginChallenge}, nil)
	login := `{"email":"user@example.com","password":"secret"}`

	tests := map[string]struct{ got, want int }{
		"login limited":  {perform(limited.LoginManualHandler, "/login", "/login", login), http.StatusTooManyRequests},
		"verify limited": {perform(limited.VerifyOTPHandler, "/v/:user_id", "/v/"+id, `{"otp":"123456"}`), http.StatusTooManyRequests},
		"resend limited": {perform(limited.ResendOTPHandler, "/r/:user_id", "/r/"+id, ""), http.StatusTooManyRequests},
		"resend expired": {perform(expired.ResendOTPHandler, "/r/:user_id", "/r/"+id, ""), http.StatusUnauthorized},
	}
	for name, test := range tests {
		if test.got != test.want {
			t.Errorf("%s: status = %d, want %d", name, test.got, test.want)
		}
	}
}

func TestAccessErrorsStatusCodes(t *testing.T) {
	id := uuid.NewString()
	cases := map[error]int{
		services.ErrPrivilegeEscalation: http.StatusForbidden,
		services.ErrProtectedRole:       http.StatusForbidden,
		services.ErrRoleInUse:           http.StatusConflict,
	}
	for err, want := range cases {
		roles := NewRoleAndPermissionHandler(failingRoleService{err: err})
		if got := perform(roles.DeleteRoleAndPermissionHandler, "/d/:role_id", "/d/"+id, ""); got != want {
			t.Errorf("role %v: status = %d, want %d", err, got, want)
		}
		employees := NewEmployeeManagementHandler(failingEmployeeService{err: err})
		if got := perform(employees.DeleteEmployeeHandler, "/d/:employee_id", "/d/"+id, ""); got != want {
			t.Errorf("employee %v: status = %d, want %d", err, got, want)
		}
	}
}
