package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"humadify/internal/pages/services"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestPublicDetailHidesInternalErrors(t *testing.T) {
	for _, err := range []error{
		&pgconn.PgError{Message: "relation users does not exist", Code: "42P01"},
		fmt.Errorf("failed to create user: %w", errors.New("duplicate key")),
		errors.New("ERROR: value too long (SQLSTATE 22001)"),
	} {
		if detail := publicDetail(err); detail != "" {
			t.Errorf("leaked %q", detail)
		}
	}
	if detail := publicDetail(errors.New("duplicate position")); detail != "duplicate position" {
		t.Errorf("plain message = %q", detail)
	}
}

func TestMoreStatusCodes(t *testing.T) {
	login := `{"email":"user@example.com","password":"secret"}`
	credentials := NewAuthHandler(failingAuthService{err: services.ErrInvalidCredentials}, nil)
	if got := perform(credentials.LoginManualHandler, "/login", "/login", login); got != http.StatusUnauthorized {
		t.Errorf("wrong password: status = %d, want 401", got)
	}
}

func TestProfileUpdateRejectsInvalidInput(t *testing.T) {
	for field, value := range map[string]string{
		"birthDate":         "31-12-2000",
		"certificationJSON": "not json",
		"childrenJSON":      "{",
	} {
		service := &capturingProfileService{}
		got := performMultipart(t, NewEmployeeProfileHandler(service).UpdateEmployeeProfileHandler,
			map[string]string{field: value}, "ignored")
		if got != http.StatusBadRequest || strings.Contains(string(service.received), value) {
			t.Errorf("%s: status = %d, want 400", field, got)
		}
	}
}
