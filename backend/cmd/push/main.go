package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/2431-messenger/backend/internal/push"
	"github.com/2431-messenger/backend/pkg/config"
	"github.com/2431-messenger/backend/pkg/database"
	"github.com/2431-messenger/backend/pkg/events"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Database
	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Redis
	redisClient, err := database.NewRedisClient(cfg.RedisURL)
	if err != nil {
		slog.Error("failed to connect to redis", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	// Sender
	var sender push.Sender
	if cfg.PushDryRun {
		slog.Info("push service running in dry-run mode")
		sender = &push.DryRunSender{}
	} else {
		slog.Info("push service running in live mode")
		// TODO: Initialize real FCM/APNs sender
		sender = &push.DryRunSender{}
	}

	// Worker
	subscriber := events.NewSubscriber(redisClient)
	worker := push.NewWorker(subscriber, redisClient, pool, sender)

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		slog.Info("shutting down push service...")
		cancel()
	}()

	slog.Info("starting push service")
	if err := worker.Run(ctx); err != nil {
		slog.Error("push worker error", "error", err)
		os.Exit(1)
	}
}
