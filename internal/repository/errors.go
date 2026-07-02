package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// uniqueViolationCode is the PostgreSQL SQLSTATE for a unique-constraint
// violation. It is used to detect duplicate-key errors at the repository layer.
const uniqueViolationCode = "23505"

// ErrNotFound is the sentinel returned when a query that expects at least one
// row finds none. The service layer maps this to a 404 NOT_FOUND AppError so
// the repository stays independent of the HTTP/render layer.
var ErrNotFound = errors.New("repository: resource not found")

// ErrConflict is the sentinel returned when a write violates a unique
// constraint. The service layer maps this to a 409 CONFLICT AppError.
var ErrConflict = errors.New("repository: unique constraint violation")

// IsUniqueViolation reports whether err (or any error it wraps) is a PostgreSQL
// unique-constraint violation (SQLSTATE 23505). Aggregate repositories use this
// to translate duplicate-key failures into ErrConflict.
func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == uniqueViolationCode
	}
	return false
}

// translateError normalizes a raw pgx/pgconn error into a repository sentinel
// where one applies. A unique-constraint violation becomes ErrConflict; all
// other errors are returned unchanged so callers retain the original cause.
func translateError(err error) error {
	if err == nil {
		return nil
	}
	if IsUniqueViolation(err) {
		return ErrConflict
	}
	return err
}
