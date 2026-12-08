package tenant

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var canonicalUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type ID string

func ParseID(value string) (ID, error) {
	if !canonicalUUID.MatchString(value) {
		return "", fmt.Errorf("tenant ID must be a UUID")
	}
	return ID(strings.ToLower(value)), nil
}

type DB struct {
	pool *pgxpool.Pool
}

func Wrap(pool *pgxpool.Pool) *DB {
	return &DB{pool: pool}
}

func Open(ctx context.Context, databaseURL string) (*DB, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("open database pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &DB{pool: pool}, nil
}

func (db *DB) Close() {
	db.pool.Close()
}

// WithTenant runs tenant-scoped statements in one SERIALIZABLE transaction.
// The ID must come from an authenticated membership, never from a request field.
// The callback can be retried, so it must contain database operations only.
func (db *DB) WithTenant(ctx context.Context, id ID, fn func(pgx.Tx) error) error {
	if _, err := ParseID(string(id)); err != nil {
		return err
	}
	for attempt := 0; attempt < 5; attempt++ {
		tx, err := db.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
		if err != nil {
			return fmt.Errorf("begin tenant transaction: %w", err)
		}

		// id is a validated canonical UUID, so this literal cannot contain SQL.
		if _, err := tx.Exec(ctx, "SET LOCAL application_name = 'estoque."+strings.ToLower(string(id))+"'"); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("bind tenant transaction context: %w", err)
		}
		if err := fn(tx); err != nil {
			_ = tx.Rollback(ctx)
			if isSerializationFailure(err) && attempt < 4 {
				if err := waitRetry(ctx, attempt); err != nil {
					return err
				}
				continue
			}
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			if isSerializationFailure(err) && attempt < 4 {
				if err := waitRetry(ctx, attempt); err != nil {
					return err
				}
				continue
			}
			return fmt.Errorf("commit tenant transaction: %w", err)
		}
		return nil
	}
	return fmt.Errorf("tenant transaction exhausted serialization retries")
}

func isSerializationFailure(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "40001"
}

func waitRetry(ctx context.Context, attempt int) error {
	delay := time.Duration(attempt+1) * 20 * time.Millisecond
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
