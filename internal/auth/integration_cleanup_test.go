package auth

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func withAuthIntegrationCleanup(ctx context.Context, migrator *pgxpool.Pool, tenantID string, cleanup func(pgx.Tx) error) error {
	return tenant.Wrap(migrator).WithTenant(ctx, tenant.ID(tenantID), cleanup)
}

func TestAuthIntegrationCleanupRetriesSerializationDB(t *testing.T) {
	databaseURL := os.Getenv("MIGRATOR_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("MIGRATOR_DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	migrator, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer migrator.Close()

	attempts := 0
	err = withAuthIntegrationCleanup(ctx, migrator, "00000000-0000-4000-8000-000000000001", func(pgx.Tx) error {
		attempts++
		if attempts == 1 {
			return &pgconn.PgError{Code: "40001", Message: "test serialization conflict"}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("cleanup after retry: %v", err)
	}
	if attempts != 2 {
		t.Fatalf("cleanup attempts = %d, want 2", attempts)
	}
}
