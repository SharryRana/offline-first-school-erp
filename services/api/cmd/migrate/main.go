package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"school-erp/services/api/internal/config"
	"school-erp/services/api/internal/migration"
	"school-erp/services/api/internal/storage/postgres"
)

func main() {
	direction := "up"
	if len(os.Args) > 1 {
		direction = os.Args[1]
	}

	if direction != "up" {
		log.Fatalf("unsupported migration direction %q; only 'up' is available in Phase 0", direction)
	}

	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := postgres.Connect(ctx, cfg.PostgresURL)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer db.Close()

	if err := migration.ApplyUp(ctx, db, "./migrations"); err != nil {
		log.Fatalf("apply migrations: %v", err)
	}

	fmt.Println("migrations applied successfully")
}
