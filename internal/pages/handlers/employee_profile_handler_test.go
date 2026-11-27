package handlers

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type capturingProfileService struct {
	services.EmployeeProfileServiceInterface
	received []byte
}

func (s *capturingProfileService) UpdateEmployeeProfile(_, _ uuid.UUID, req *dto.UpdateEmployeeProfileRequest, _ string) (*dto.EmployeeDetailResponse, error) {
	encoded, err := json.Marshal(req)
	s.received = encoded
	return &dto.EmployeeDetailResponse{}, err
}

func TestSelfServiceProfileUpdateIgnoresPayrollFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &capturingProfileService{}
	handler := NewEmployeeProfileHandler(service)

	router := gin.New()
	router.PUT("/update", func(c *gin.Context) {
		c.Set(middleware.CtxUserIDKey, uuid.NewString())
		c.Set(middleware.CtxCompanyProfileIDKey, uuid.NewString())
	}, handler.UpdateEmployeeProfileHandler)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for field, value := range map[string]string{
		"address":     "Jalan Mawar",
		"basicSalary": "999999999",
		"allowances":  "888888888",
		"totalIncome": "777777777",
	} {
		if err := writer.WriteField(field, value); err != nil {
			t.Fatalf("write field: %v", err)
		}
	}
	_ = writer.Close()
	request := httptest.NewRequest(http.MethodPut, "/update", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body)
	}
	received := string(service.received)
	if !strings.Contains(received, "Jalan Mawar") {
		t.Fatalf("regular field was not passed on: %s", received)
	}
	for _, amount := range []string{"999999999", "888888888", "777777777"} {
		if strings.Contains(received, amount) {
			t.Fatalf("payroll value %s reached the service: %s", amount, received)
		}
	}
}
