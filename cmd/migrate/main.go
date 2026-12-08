package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/PuraFome/Pure-ERP/internal/migrate"
)

func main() {
	databaseURL := os.Getenv("MIGRATOR_DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("MIGRATOR_DATABASE_URL é obrigatório")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := migrate.Run(ctx, databaseURL); err != nil {
		log.Fatal(err)
	}
}
