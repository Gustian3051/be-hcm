package handlers

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"humadify/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func performMultipart(t *testing.T, handler gin.HandlerFunc, fields map[string]string, fileField string) int {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for name, value := range fields {
		if err := writer.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	part, err := writer.CreateFormFile(fileField, "a.pdf")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte("x"))
	_ = writer.Close()

	router := gin.New()
	router.POST("/", func(c *gin.Context) {
		c.Set(middleware.CtxUserIDKey, uuid.NewString())
		c.Set(middleware.CtxCompanyProfileIDKey, uuid.NewString())
	}, handler)
	request := httptest.NewRequest(http.MethodPost, "/", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response.Code
}
