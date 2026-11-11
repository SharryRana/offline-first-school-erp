package main

import (
	"context"
	"fmt"
	"log"

	"school-erp/services/api/internal/config"
	"school-erp/services/api/internal/storage/postgres"
)

func main() {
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

	if _, err := db.Exec(ctx, `
    CREATE TABLE IF NOT EXISTS seed_history (
      name TEXT PRIMARY KEY,
      applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    )
  `); err != nil {
		log.Fatalf("ensure seed history: %v", err)
	}

	seedName := "phase0_baseline"
	var exists bool
	if err := db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM seed_history WHERE name = $1)`, seedName).Scan(&exists); err != nil {
		log.Fatalf("check seed marker: %v", err)
	}

	if exists {
		fmt.Println("seed already applied")
		return
	}

	if _, err := db.Exec(ctx, `INSERT INTO seed_history (name) VALUES ($1)`, seedName); err != nil {
		log.Fatalf("insert seed marker: %v", err)
	}

	fmt.Println("seed applied successfully")
}
