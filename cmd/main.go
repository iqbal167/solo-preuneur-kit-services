package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/iqbal167/solo-preuneur-kit-services/internal/app"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/config"
	"github.com/iqbal167/solo-preuneur-kit-services/pkg/logger"
	"github.com/iqbal167/solo-preuneur-kit-services/pkg/server"
)

func main() {
	// Create context that listens for the interrupt signal from the OS
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Application failed: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize logger with config
	log := logger.New(&logger.Config{
		Level:  slog.LevelInfo,
		Format: logger.FormatJSON,
	})
	log.Info("Starting application", "version", cfg.App.Version)

	// Initialize application with dependencies
	application, err := app.New(ctx, app.Dependencies{
		Config: cfg,
		Logger: log,
	})
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Setup graceful shutdown
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if shutdownErr := application.Shutdown(shutdownCtx); shutdownErr != nil {
			log.Error("Failed to shutdown application gracefully", "error", err)
		}
	}()

	// Get HTTP handler from application
	handler := application.HTTPHandler()

	// Create and configure server
	srv, err := server.NewServerBuilder().
		WithPort(cfg.App.Port).
		WithReadTimeout(5 * time.Second).
		WithWriteTimeout(10 * time.Second).
		WithIdleTimeout(120 * time.Second).
		WithLogLevel(slog.LevelInfo).
		WithHandler(handler).
		Build()
	if err != nil {
		return fmt.Errorf("failed to build server: %w", err)
	}

	log.Info("Server starting", "port", cfg.App.Port)

	// Start server in a goroutine
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- srv.Run()
	}()

	// Wait for interrupt signal or server error
	select {
	case <-ctx.Done():
		log.Info("Shutdown signal received")

		// Create shutdown context with timeout
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// Shutdown server gracefully
		if err := srv.ShutdownWithContext(shutdownCtx); err != nil {
			return fmt.Errorf("server shutdown failed: %w", err)
		}

		log.Info("Server shutdown completed")
		return nil

	case err := <-serverErr:
		if err != nil {
			return fmt.Errorf("server failed to start: %w", err)
		}
		return nil
	}
}
