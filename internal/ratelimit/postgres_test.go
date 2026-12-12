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
