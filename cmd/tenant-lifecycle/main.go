package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(os.Args[1:], os.Getenv("MIGRATOR_DATABASE_URL"), os.Stdout); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		log.Fatal(err)
	}
}

func run(args []string, databaseURL string, output io.Writer) error {
	flags := flag.NewFlagSet("tenant-lifecycle", flag.ContinueOnError)
	action := flags.String("action", "", "operation: export or close")
	tenantID := flags.String("tenant-id", "", "tenant UUID")
	outputPath := flags.String("output", "", "export file path; required for export")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if databaseURL == "" {
		return errors.New("MIGRATOR_DATABASE_URL is required")
	}
	id, err := tenant.ParseID(*tenantID)
	if err != nil {
		return errors.New("--tenant-id must be a valid UUID")
	}
	if *action != "export" && *action != "close" {
		return errors.New("--action must be export or close")
	}
	if *action == "export" && *outputPath == "" {
		return errors.New("--output is required for export")
	}
	if *action == "close" && *outputPath != "" {
		return errors.New("--output can only be used with export")
	}
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return errors.New("MIGRATOR_DATABASE_URL is invalid")
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return fmt.Errorf("open tenant lifecycle database connection: %w", err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("connect to tenant lifecycle database: %w", err)
	}
	switch *action {
	case "export":
		content, err := tenant.Export(ctx, pool, id)
		if err != nil {
			return err
		}
		file, err := os.OpenFile(*outputPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return fmt.Errorf("create export file without overwriting an existing file: %w", err)
		}
		if _, err := file.Write(content); err != nil {
			_ = file.Close()
			_ = os.Remove(*outputPath)
			return fmt.Errorf("write tenant export: %w", err)
		}
		if err := file.Sync(); err != nil {
			_ = file.Close()
			_ = os.Remove(*outputPath)
			return fmt.Errorf("sync tenant export: %w", err)
		}
		if err := file.Close(); err != nil {
			_ = os.Remove(*outputPath)
			return fmt.Errorf("close tenant export file: %w", err)
		}
		_, err = fmt.Fprintf(output, "Exported tenant %s to %s\n", id, *outputPath)
		return err
	case "close":
		if err := tenant.Close(ctx, pool, id); err != nil {
			return err
		}
		_, err := fmt.Fprintf(output, "Tenant %s is closing; its data has been preserved.\n", id)
		return err
	default:
		return errors.New("unsupported tenant lifecycle action")
	}
}
