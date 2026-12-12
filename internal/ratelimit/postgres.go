package ratelimit

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrInvalidPolicy = errors.New("invalid rate limit policy")

// Querier is implemented by pgxpool.Pool and keeps the limiter usable from
// services without coupling the package to a specific pool type.
type Querier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

// Allow atomically records one attempt in a shared Postgres-compatible table.
// The namespace separates unrelated operations that use the same key.
func Allow(ctx context.Context, db Querier, namespace, key string, limit int64, window time.Duration) (bool, error) {
	if db == nil || namespace == "" || key == "" || limit < 1 || window <= 0 {
		return false, ErrInvalidPolicy
	}
	hash := digest(namespace, key)
	var count int64
	err := db.QueryRow(ctx, `INSERT INTO auth_rate_limits (key_hash, window_started_at, attempt_count, updated_at)
		VALUES ($1, now(), 1, now())
		ON CONFLICT (key_hash) DO UPDATE SET
			window_started_at = CASE WHEN auth_rate_limits.window_started_at < now() - ($2::INT8 * INTERVAL '1 millisecond') THEN now() ELSE auth_rate_limits.window_started_at END,
			attempt_count = CASE WHEN auth_rate_limits.window_started_at < now() - ($2::INT8 * INTERVAL '1 millisecond') THEN 1 ELSE auth_rate_limits.attempt_count + 1 END,
			updated_at = now()
		RETURNING attempt_count`, hash[:], window.Milliseconds()).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("record rate limit attempt: %w", err)
	}
	return count <= limit, nil
}

// Clear removes the counter for the exact namespace/key pair.
func Clear(ctx context.Context, db Querier, namespace, key string) error {
	if db == nil || namespace == "" || key == "" {
		return ErrInvalidPolicy
	}
	hash := digest(namespace, key)
	if _, err := db.Exec(ctx, `DELETE FROM auth_rate_limits WHERE key_hash = $1`, hash[:]); err != nil {
		return fmt.Errorf("clear rate limit: %w", err)
	}
	return nil
}

func digest(namespace, key string) [32]byte {
	return sha256.Sum256([]byte("pure-erp:" + namespace + ":" + key))
}
