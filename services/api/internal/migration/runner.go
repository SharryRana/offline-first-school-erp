package migration

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ApplyUp(ctx context.Context, db *pgxpool.Pool, dir string) error {
	if err := ensureMigrationTable(ctx, db); err != nil {
		return err
	}

	files, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read migration dir: %w", err)
	}

	var upFiles []string
	for _, f := range files {
		if strings.HasSuffix(f.Name(), ".up.sql") {
			upFiles = append(upFiles, filepath.Join(dir, f.Name()))
		}
	}
	sort.Strings(upFiles)

	for _, file := range upFiles {
		version := filepath.Base(file)

		var exists bool
		if err := db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)`, version).Scan(&exists); err != nil {
			return fmt.Errorf("check migration %s: %w", version, err)
		}
		if exists {
			continue
		}

		sqlBytes, readErr := os.ReadFile(file)
		if readErr != nil {
			return fmt.Errorf("read migration file %s: %w", file, readErr)
		}

		tx, txErr := db.Begin(ctx)
		if txErr != nil {
			return txErr
		}

		if _, execErr := tx.Exec(ctx, string(sqlBytes)); execErr != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("apply migration %s: %w", version, execErr)
		}

		if _, execErr := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, version); execErr != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("record migration %s: %w", version, execErr)
		}

		if commitErr := tx.Commit(ctx); commitErr != nil {
			return commitErr
		}
	}

	return nil
}

func ensureMigrationTable(ctx context.Context, db *pgxpool.Pool) error {
	_, err := db.Exec(ctx, `
    CREATE TABLE IF NOT EXISTS schema_migrations (
      version TEXT PRIMARY KEY,
      applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    )
  `)
	return err
}
