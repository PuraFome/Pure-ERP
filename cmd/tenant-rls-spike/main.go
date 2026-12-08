package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

const (
	tenantA = "11111111-1111-4111-8111-111111111111"
	tenantB = "22222222-2222-4222-8222-222222222222"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	config.MaxConns = 1 // Sequential transactions must reuse one pooled connection.
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return fmt.Errorf("create connection pool: %w", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("connect as runtime role: %w", err)
	}

	marker := time.Now().UTC().Format("20060102T150405.000000000")
	if err := insertAndCheckTenant(ctx, pool, tenantA, tenantA, tenantB, marker+"-a"); err != nil {
		return err
	}
	if err := insertAndCheckTenant(ctx, pool, tenantB, tenantB, tenantA, marker+"-b"); err != nil {
		return err
	}
	if err := checkNoContext(ctx, pool); err != nil {
		return err
	}
	if err := checkWriteBoundary(ctx, pool, tenantA, tenantB, marker+"-denied"); err != nil {
		return err
	}
	if err := checkMalformedContext(ctx, pool); err != nil {
		return err
	}
	retries, err := checkSerializableRetry(ctx, pool)
	if err != nil {
		return err
	}

	fmt.Println("PASS: tenant rows are isolated in both directions")
	fmt.Println("PASS: SET LOCAL context resets when the pooled connection is reused")
	fmt.Println("PASS: WITH CHECK rejects writes into another tenant")
	fmt.Println("PASS: malformed tenant context fails closed")
	fmt.Printf("PASS: SERIALIZABLE contention retries without a lost update (retries=%d)\n", retries)
	return nil
}

func insertAndCheckTenant(ctx context.Context, pool *pgxpool.Pool, tenantID, rowTenantID, hiddenTenantID, marker string) error {
	tx, err := beginTenantTx(ctx, pool, tenantID)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var visible int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM public.tenant_rls_spike WHERE tenant_id = $1`, hiddenTenantID).Scan(&visible); err != nil {
		return fmt.Errorf("query hidden tenant %s: %w", hiddenTenantID, err)
	}
	if visible != 0 {
		return fmt.Errorf("tenant %s can read tenant %s rows", tenantID, hiddenTenantID)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO public.tenant_rls_spike (tenant_id, marker) VALUES ($1, $2)`, rowTenantID, marker); err != nil {
		return fmt.Errorf("insert tenant %s row: %w", tenantID, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tenant %s transaction: %w", tenantID, err)
	}
	return nil
}

func checkNoContext(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return fmt.Errorf("begin transaction without tenant: %w", err)
	}
	defer tx.Rollback(ctx)

	var applicationName string
	if err := tx.QueryRow(ctx, `SELECT current_setting('application_name', true)`).Scan(&applicationName); err != nil {
		return fmt.Errorf("read pooled application_name: %w", err)
	}
	if strings.HasPrefix(applicationName, "estoque.") {
		return fmt.Errorf("tenant context leaked across pooled transactions: %q", applicationName)
	}
	var visible int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM public.tenant_rls_spike`).Scan(&visible); err != nil {
		return fmt.Errorf("query without tenant context: %w", err)
	}
	if visible != 0 {
		return fmt.Errorf("tenant context is required; query without context returned %d rows", visible)
	}
	return tx.Commit(ctx)
}

func checkWriteBoundary(ctx context.Context, pool *pgxpool.Pool, tenantID, otherTenantID, marker string) error {
	tx, err := beginTenantTx(ctx, pool, tenantID)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `INSERT INTO public.tenant_rls_spike (tenant_id, marker) VALUES ($1, $2)`, otherTenantID, marker)
	if err == nil {
		return fmt.Errorf("tenant %s inserted a row for tenant %s", tenantID, otherTenantID)
	}
	return nil
}

func checkMalformedContext(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return fmt.Errorf("begin malformed-context transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SET LOCAL application_name = 'estoque.not-a-uuid'`); err != nil {
		return fmt.Errorf("set malformed context: %w", err)
	}
	var visible int
	err = tx.QueryRow(ctx, `SELECT count(*) FROM public.tenant_rls_spike`).Scan(&visible)
	if err == nil {
		return fmt.Errorf("malformed context unexpectedly returned %d rows", visible)
	}
	return nil
}

func checkSerializableRetry(ctx context.Context, pool *pgxpool.Pool) (int32, error) {
	retryConfig := pool.Config()
	retryConfig.MaxConns = 2
	retryPool, err := pgxpool.NewWithConfig(ctx, retryConfig)
	if err != nil {
		return 0, fmt.Errorf("create concurrent retry pool: %w", err)
	}
	defer retryPool.Close()

	tx, err := beginTenantTx(ctx, retryPool, tenantA)
	if err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO public.tenant_retry_spike (tenant_id, value) VALUES ($1, 0) ON CONFLICT (tenant_id) DO UPDATE SET value = 0`, tenantA); err != nil {
		_ = tx.Rollback(ctx)
		return 0, fmt.Errorf("prepare retry counter: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit retry counter setup: %w", err)
	}

	ready := make(chan struct{}, 2)
	start := make(chan struct{})
	results := make(chan error, 2)
	var retryCount atomic.Int32
	for range 2 {
		go func() {
			results <- incrementWithRetry(ctx, retryPool, tenantA, ready, start, &retryCount)
		}()
	}

	for range 2 {
		select {
		case <-ready:
		case <-ctx.Done():
			close(start)
			return retryCount.Load(), fmt.Errorf("wait for concurrent serializable reads: %w", ctx.Err())
		}
	}
	close(start)
	for range 2 {
		if err := <-results; err != nil {
			return retryCount.Load(), err
		}
	}

	verifyTx, err := beginTenantTx(ctx, retryPool, tenantA)
	if err != nil {
		return retryCount.Load(), err
	}
	defer verifyTx.Rollback(ctx)
	var value int64
	if err := verifyTx.QueryRow(ctx, `SELECT value FROM public.tenant_retry_spike WHERE tenant_id = $1`, tenantA).Scan(&value); err != nil {
		return retryCount.Load(), fmt.Errorf("read retry counter: %w", err)
	}
	if value != 2 {
		return retryCount.Load(), fmt.Errorf("serializable retry lost an update: got %d, want 2", value)
	}
	if retryCount.Load() == 0 {
		return 0, errors.New("contention completed without observing a serialization retry")
	}
	return retryCount.Load(), nil
}

func incrementWithRetry(ctx context.Context, pool *pgxpool.Pool, tenantID string, ready chan<- struct{}, start <-chan struct{}, retries *atomic.Int32) error {
	for attempt := 0; attempt < 10; attempt++ {
		tx, err := beginTenantTx(ctx, pool, tenantID)
		if err != nil {
			if isSerializationRetry(err) {
				retries.Add(1)
				continue
			}
			return err
		}

		var value int64
		if err := tx.QueryRow(ctx, `SELECT value FROM public.tenant_retry_spike WHERE tenant_id = $1`, tenantID).Scan(&value); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("read serializable counter: %w", err)
		}
		if attempt == 0 {
			ready <- struct{}{}
			select {
			case <-start:
			case <-ctx.Done():
				_ = tx.Rollback(ctx)
				return ctx.Err()
			}
		}

		if _, err := tx.Exec(ctx, `UPDATE public.tenant_retry_spike SET value = $1 WHERE tenant_id = $2`, value+1, tenantID); err != nil {
			_ = tx.Rollback(ctx)
			if isSerializationRetry(err) {
				retries.Add(1)
				continue
			}
			return fmt.Errorf("update serializable counter: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			if isSerializationRetry(err) {
				retries.Add(1)
				continue
			}
			return fmt.Errorf("commit serializable counter: %w", err)
		}
		return nil
	}
	return errors.New("serializable retry limit exceeded")
}

func isSerializationRetry(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "40001"
}

func beginTenantTx(ctx context.Context, pool *pgxpool.Pool, tenantID string) (pgx.Tx, error) {
	if !uuidPattern.MatchString(tenantID) {
		return nil, fmt.Errorf("tenant ID is not a valid UUID: %q", tenantID)
	}
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return nil, fmt.Errorf("begin tenant transaction: %w", err)
	}
	statement := "SET LOCAL application_name = 'estoque." + tenantID + "'"
	if _, err := tx.Exec(ctx, statement); err != nil {
		_ = tx.Rollback(ctx)
		return nil, fmt.Errorf("set tenant context: %w", err)
	}
	return tx, nil
}
