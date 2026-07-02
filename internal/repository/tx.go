package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// txBeginner is the subset of the pool API needed to start a transaction. Using
// an interface keeps WithTx testable and decoupled from *pgxpool.Pool.
type txBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// WithTx begins a transaction on beginner, invokes fn with the transaction, and
// commits when fn returns nil. If fn returns an error the transaction is rolled
// back and the error is returned. If fn panics the transaction is rolled back
// and the panic is re-raised so callers see the original failure.
//
// Rollback errors are ignored when the transaction is already closed
// (pgx.ErrTxClosed), which happens after a successful commit.
func WithTx(ctx context.Context, beginner txBeginner, fn func(pgx.Tx) error) (err error) {
	tx, err := beginner.Begin(ctx)
	if err != nil {
		return fmt.Errorf("repository: begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			// Roll back, then re-panic so the caller's recovery logic runs.
			rollback(ctx, tx)
			panic(p)
		}
		if err != nil {
			rollback(ctx, tx)
		}
	}()

	if err = fn(tx); err != nil {
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("repository: commit transaction: %w", err)
	}
	return nil
}

// rollback aborts tx, ignoring the benign "already closed" error that occurs
// when the transaction was already committed. Any other rollback error is
// intentionally discarded: the original fn/commit error is the meaningful one
// to surface to the caller.
func rollback(ctx context.Context, tx pgx.Tx) {
	if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
		_ = rbErr
	}
}
