package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"school-erp/services/api/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx); err != nil {
		log.Fatalf("api startup failed: %v", err)
	}
}
