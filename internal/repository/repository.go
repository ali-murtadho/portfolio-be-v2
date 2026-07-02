package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Querier is the minimal query surface shared by *pgxpool.Pool and pgx.Tx.
// Aggregate repository methods accept a Querier so the same code path can run
// either directly against the pool or inside a transaction (see WithTx). The
// method set matches the pgx signatures so both types satisfy it.
type Querier interface {
	// Exec runs a statement that returns no rows, reporting the command tag.
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	// Query runs a statement that returns rows.
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	// QueryRow runs a statement expected to return at most one row.
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Compile-time assertions that the concrete pgx types satisfy Querier.
var (
	_ Querier = (*pgxpool.Pool)(nil)
	_ Querier = (pgx.Tx)(nil)
)

// Base is the shared foundation embedded by aggregate repositories. It owns the
// connection pool and exposes the building blocks (the pool itself plus the
// transaction helper) needed for clean JSON-backed data access (Req 1.2).
type Base struct {
	pool *pgxpool.Pool
}

// NewBase constructs a Base wrapping the given connection pool.
func NewBase(pool *pgxpool.Pool) *Base {
	return &Base{pool: pool}
}

// Pool returns the underlying connection pool. It also satisfies Querier, so it
// can be passed to QueryAll/QueryOne for non-transactional reads and writes.
func (b *Base) Pool() *pgxpool.Pool {
	return b.pool
}

// WithTx runs fn inside a transaction on this repository's pool, committing on
// success and rolling back on error or panic (see the package-level WithTx).
func (b *Base) WithTx(ctx context.Context, fn func(pgx.Tx) error) error {
	return WithTx(ctx, b.pool, fn)
}

// NewPool opens and configures a PostgreSQL connection pool for the given DSN.
// Centralizing pool creation here lets the server entrypoint and future tooling
// share a single, consistent configuration path.
func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	return pgxpool.NewWithConfig(ctx, cfg)
}
