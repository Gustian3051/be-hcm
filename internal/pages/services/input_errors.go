package services

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidCredentials  = errors.New("email atau password salah")
	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
	ErrInvalidInput        = errors.New("invalid input")
)

func invalidInput(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalidInput}, args...)...)
}
