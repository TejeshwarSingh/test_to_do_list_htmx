// Package db opens and verifies the PostgreSQL connection pool used by the
// application. We use pgxpool so handlers can share a pool across requests.
package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Open builds a *pgxpool.Pool from the given libpq connection string and
// verifies connectivity with a single Ping. The provided context bounds the
// connection + ping attempt so callers can apply a startup deadline.
func Open(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open pgx pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return pool, nil
}
