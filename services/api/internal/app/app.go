package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/redis/go-redis/v9"

	"school-erp/services/api/internal/academics"
	"school-erp/services/api/internal/config"
	"school-erp/services/api/internal/httpserver"
	"school-erp/services/api/internal/iam"
	"school-erp/services/api/internal/observability"
	"school-erp/services/api/internal/storage/postgres"
	"school-erp/services/api/internal/storage/valkey"
	"school-erp/services/api/internal/syncsvc"
)

type redisPinger struct {
	client *redis.Client
}

func (r redisPinger) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

func Run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger := observability.NewLogger(cfg.LogLevel)

	pg, err := postgres.Connect(ctx, cfg.PostgresURL)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pg.Close()

	cache, err := valkey.Connect(ctx, cfg.ValkeyAddr, cfg.ValkeyPassword, cfg.ValkeyDB)
	if err != nil {
		return fmt.Errorf("connect valkey: %w", err)
	}
	defer cache.Close()

	iamService := iam.NewService(pg)
	syncService := syncsvc.NewService(pg)
	academicsService := academics.NewService(pg)

	handler := httpserver.New(httpserver.RouterDeps{
		Logger:         logger,
		AllowedOrigins: cfg.AllowedOrigins,
		Postgres:       pg,
		Valkey:         redisPinger{client: cache},
		IAM:            iamService,
		Sync:           syncService,
		Academics:      academicsService,
	})

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: handler,
	}

	errCh := make(chan error, 1)

	go func() {
		logger.Info("api_starting",
			slog.String("port", cfg.Port),
			slog.String("env", cfg.AppEnv),
		)
		if serveErr := srv.ListenAndServe(); serveErr != nil && serveErr != http.ErrServerClosed {
			errCh <- serveErr
		}
	}()

	select {
	case <-ctx.Done():
		logger.Info("api_shutting_down")
		return srv.Shutdown(context.Background())
	case serveErr := <-errCh:
		return serveErr
	}
}
