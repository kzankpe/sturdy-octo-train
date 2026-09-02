package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kzankpe/sturdy-octo-train/internal/platform/config"
	httpserver "github.com/kzankpe/sturdy-octo-train/internal/platform/http"
	"github.com/kzankpe/sturdy-octo-train/internal/platform/logging"
	"github.com/kzankpe/sturdy-octo-train/internal/platform/postgres"
	redisclient "github.com/kzankpe/sturdy-octo-train/internal/platform/redis"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error(
			"failed to load configuration",
			slog.Any("error", err),
		)

		os.Exit(1)
	}

	logger := logging.New(
		cfg.App.Env,
		cfg.Log.Level,
	)

	ctx := context.Background()

	db, err := postgres.New(
		ctx,
		cfg.Database,
	)
	if err != nil {
		logger.Error(
			"failed to initialize postgres",
			slog.Any("error", err),
		)

		os.Exit(1)
	}
	defer db.Close()

	redis, err := redisclient.New(
		ctx,
		cfg.Redis,
	)
	if err != nil {
		logger.Error(
			"failed to initialize redis",
			slog.Any("error", err),
		)

		os.Exit(1)
	}
	defer redis.Close()

	router := httpserver.NewRouter(
		logger,
		db,
		redis,
	)

	server := httpserver.NewServer(
		cfg.App,
		logger,
		router,
	)

	serverErrors := make(chan error, 1)

	go func() {
		serverErrors <- server.Start()
	}()

	logger.Info(
		"application started",
		slog.String("app", cfg.App.Name),
		slog.String("environment", cfg.App.Env),
	)

	shutdownSignal := make(chan os.Signal, 1)

	signal.Notify(
		shutdownSignal,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	select {
	case err := <-serverErrors:
		logger.Error(
			"HTTP server stopped",
			slog.Any("error", err),
		)

		os.Exit(1)

	case signal := <-shutdownSignal:
		logger.Info(
			"shutdown signal received",
			slog.String("signal", signal.String()),
		)
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error(
			"HTTP server shutdown failed",
			slog.Any("error", err),
		)

		os.Exit(1)
	}

	logger.Info("application stopped")
}
