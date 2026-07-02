package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// QueryAll runs the query and collects every result row into a slice of T,
// mapping columns to struct fields by name (pgx.RowToStructByName). It is the
// shared read helper for list endpoints, keeping data access uniform across
// aggregates so handlers can serialize results as JSON (Req 1.2).
//
// A query that matches no rows yields an empty, non-nil slice rather than an
// error.
func QueryAll[T any](ctx context.Context, db Querier, sql string, args ...any) ([]T, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, translateError(err)
	}
	results, err := pgx.CollectRows(rows, pgx.RowToStructByName[T])
	if err != nil {
		return nil, translateError(err)
	}
	return results, nil
}

// QueryOne runs the query and collects exactly one result row into a T, mapping
// columns to struct fields by name. When the query returns no rows it reports
// ErrNotFound so callers can translate it into a 404 without inspecting pgx
// internals.
func QueryOne[T any](ctx context.Context, db Querier, sql string, args ...any) (T, error) {
	var zero T
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return zero, translateError(err)
	}
	result, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[T])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return zero, ErrNotFound
		}
		return zero, translateError(err)
	}
	return result, nil
}
