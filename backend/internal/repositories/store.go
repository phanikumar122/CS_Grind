// Package repositories owns database access. Services depend on this package
// instead of importing generated sqlc types directly.
package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"csgrind/backend/internal/db/sqlc"
)

// Store bundles the connection pool and the sqlc query set. A transaction-bound
// Store is passed to InTx callbacks and must not escape the callback.
type Store struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

// New creates a Store backed by pool.
func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: sqlc.New(pool)}
}

// Ping checks database connectivity.
func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

// InTx runs fn inside a database transaction. The transaction commits only if
// fn returns nil; any error or panic rolls it back.
func (s *Store) InTx(ctx context.Context, fn func(tx *Store) error) (err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(context.WithoutCancel(ctx))
			panic(p)
		}
		if err != nil {
			_ = tx.Rollback(context.WithoutCancel(ctx))
			return
		}
		if commitErr := tx.Commit(ctx); commitErr != nil {
			err = fmt.Errorf("commit transaction: %w", commitErr)
		}
	}()

	return fn(&Store{pool: s.pool, q: s.q.WithTx(tx)})
}

// Curriculum returns curriculum queries bound to this store (pool or tx).
func (s *Store) Curriculum() *CurriculumRepository {
	return &CurriculumRepository{q: s.q}
}
