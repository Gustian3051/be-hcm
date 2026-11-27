package handlers

import (
	"errors"
	"net"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// publicDetail returns the error text only when it is a plain message. Wrapped,
// database and network errors describe internals and stay in the server log.
func publicDetail(err error) string {
	var databaseError *pgconn.PgError
	var networkError net.Error
	if errors.As(err, &databaseError) || errors.As(err, &networkError) || errors.Unwrap(err) != nil ||
		strings.Contains(err.Error(), "SQLSTATE") {
		return ""
	}
	return err.Error()
}
