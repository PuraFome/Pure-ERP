package ratelimit

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDigestSeparatesNamespacesAndKeys(t *testing.T) {
	if digest("auth", "same") == digest("catalog", "same") {
		t.Fatal("different namespaces must have independent counters")
	}
	if digest("auth", "first") == digest("auth", "second") {
		t.Fatal("different keys must have independent counters")
	}
	if digest("auth", "same") != digest("auth", "same") {
		t.Fatal("the same namespace and key must produce a stable shared counter")
	}
}

func TestAllowRejectsInvalidPolicy(t *testing.T) {
	for _, tc := range []struct {
		name      string
		namespace string
		key       string
		limit     int64
		window    time.Duration
	}{
		{name: "empty namespace", namespace: "", key: "x", limit: 1, window: time.Minute},
		{name: "empty key", namespace: "catalog", key: "", limit: 1, window: time.Minute},
		{name: "zero limit", namespace: "catalog", key: "x", limit: 0, window: time.Minute},
		{name: "negative limit", namespace: "catalog", key: "x", limit: -1, window: time.Minute},
		{name: "zero window", namespace: "catalog", key: "x", limit: 1, window: 0},
		{name: "nil database", namespace: "catalog", key: "x", limit: 1, window: time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			allowed, err := Allow(t.Context(), nil, tc.namespace, tc.key, tc.limit, tc.window)
			if allowed || !errors.Is(err, ErrInvalidPolicy) {
				t.Fatalf("Allow() = (%v, %v), want (false, ErrInvalidPolicy)", allowed, err)
			}
		})
	}
}

func TestClearRejectsInvalidPolicy(t *testing.T) {
	if err := Clear(t.Context(), nil, "catalog", "source"); !errors.Is(err, ErrInvalidPolicy) {
		t.Fatalf("Clear() error = %v, want ErrInvalidPolicy", err)
	}
}

func TestPruneExpiredRejectsNilDatabase(t *testing.T) {
	if _, err := PruneExpired(t.Context(), nil); !errors.Is(err, ErrInvalidPolicy) {
		t.Fatalf("PruneExpired() error = %v, want ErrInvalidPolicy", err)
	}
}

func TestPruneExpiredDB(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	namespace := "rate-limit-prune-test"
	oldKey := fmt.Sprintf("old-%d", time.Now().UnixNano())
	newKey := fmt.Sprintf("new-%d", time.Now().UnixNano())
	for _, key := range []string{oldKey, newKey} {
		if _, err := Allow(ctx, pool, namespace, key, 3, time.Minute); err != nil {
			t.Fatalf("create rate-limit counter: %v", err)
		}
	}
	t.Cleanup(func() {
		for _, key := range []string{oldKey, newKey} {
			if err := Clear(context.Background(), pool, namespace, key); err != nil {
				t.Errorf("clear test rate limit: %v", err)
			}
		}
	})

	oldHash := digest(namespace, oldKey)
	if _, err := pool.Exec(ctx, `UPDATE auth_rate_limits SET updated_at=now()-($2::INT8 * INTERVAL '1 millisecond') WHERE key_hash=$1`, oldHash[:], (CounterRetention + time.Minute).Milliseconds()); err != nil {
		t.Fatalf("age expired test counter: %v", err)
	}

	removed, err := PruneExpired(ctx, pool)
	if err != nil {
		t.Fatalf("PruneExpired() error = %v", err)
	}
	if removed < 1 {
		t.Fatalf("PruneExpired() removed %d rows, want at least 1", removed)
	}

	newHash := digest(namespace, newKey)
	var oldCount, newCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM auth_rate_limits WHERE key_hash=$1`, oldHash[:]).Scan(&oldCount); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM auth_rate_limits WHERE key_hash=$1`, newHash[:]).Scan(&newCount); err != nil {
		t.Fatal(err)
	}
	if oldCount != 0 || newCount != 1 {
		t.Fatalf("counter rows after prune = old:%d recent:%d, want old:0 recent:1", oldCount, newCount)
	}
}

func TestAllowIsSharedAcrossPoolsDB(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	firstConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	firstConfig.MaxConns = 4
	firstPool, err := pgxpool.NewWithConfig(ctx, firstConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(firstPool.Close)
	secondConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	secondConfig.MaxConns = 4
	secondPool, err := pgxpool.NewWithConfig(ctx, secondConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(secondPool.Close)

	namespace := "rate-limit-test"
	key := fmt.Sprintf("%d", time.Now().UnixNano())
	t.Cleanup(func() {
		if err := Clear(context.Background(), firstPool, namespace, key); err != nil {
			t.Errorf("clear test rate limit: %v", err)
		}
	})

	const attempts, limit = 12, int64(5)
	var wg sync.WaitGroup
	var mu sync.Mutex
	allowed := 0
	errorsFound := make([]error, 0)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			pool := firstPool
			if i%2 == 1 {
				pool = secondPool
			}
			ok, err := Allow(ctx, pool, namespace, key, limit, time.Minute)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errorsFound = append(errorsFound, err)
				return
			}
			if ok {
				allowed++
			}
		}(i)
	}
	wg.Wait()
	if len(errorsFound) != 0 {
		t.Fatalf("rate limit attempts returned errors: %v", errorsFound)
	}
	if allowed != int(limit) {
		t.Fatalf("allowed %d of %d concurrent requests across two pools, want %d", allowed, attempts, limit)
	}
}
