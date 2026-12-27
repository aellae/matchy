// Package postgres is the only place in the project that contains SQL.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// Open connects to the database and checks that it answers.
func Open(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		// The original error can quote the address, and with it the password.
		return nil, errors.New("DATABASE_URL is not a valid PostgreSQL address")
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("opening the database: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("reaching the database: %w", err)
	}
	return pool, nil
}

func provider(pool *pgxpool.Pool, files fs.FS) (*goose.Provider, func(), error) {
	db := stdlib.OpenDBFromPool(pool)
	p, err := goose.NewProvider(goose.DialectPostgres, db, files)
	if err != nil {
		_ = db.Close()
		return nil, nil, fmt.Errorf("reading migrations: %w", err)
	}
	return p, func() { _ = db.Close() }, nil
}

// Migrate applies the migrations that are missing and returns how many it ran.
func Migrate(ctx context.Context, pool *pgxpool.Pool, files fs.FS) (int, error) {
	p, done, err := provider(pool, files)
	if err != nil {
		return 0, err
	}
	defer done()
	results, err := p.Up(ctx)
	if err != nil {
		return 0, fmt.Errorf("applying migrations: %w", err)
	}
	return len(results), nil
}

// CheckMigrated fails when the schema is older than the code. Without it, the
// server would start normally and then fail on the first query.
func CheckMigrated(ctx context.Context, pool *pgxpool.Pool, files fs.FS) error {
	p, done, err := provider(pool, files)
	if err != nil {
		return err
	}
	defer done()
	pending, err := p.HasPending(ctx)
	if err != nil {
		return fmt.Errorf("checking migrations: %w", err)
	}
	if pending {
		return errors.New("the database is missing migrations: run `mise run migrate`")
	}
	return nil
}
