package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yourusername/keep-notes/internal/api"
	"github.com/yourusername/keep-notes/internal/config"
	"github.com/yourusername/keep-notes/internal/database"
	"github.com/yourusername/keep-notes/internal/logger"
	"github.com/yourusername/keep-notes/internal/services"
)

func main() {
	// Initialize logger
	log := logger.New()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("failed to load config", "error", fmt.Sprintf("%v", err))
	}

	// Connect to database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to connect to database", "error", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.Migrate(db); err != nil {
		log.Fatal("failed to run migrations", "error", err)
	}

	log.Info("database migrations completed")

	// Initialize services
	emailService := services.NewEmailService(cfg.ResendAPIKey, cfg.FromEmail, cfg.AppURL)
	authService := services.NewAuthService(db, cfg.JWTSecret, emailService)
	noteService := services.NewNoteService(db)
	labelService := services.NewLabelService(db)
	syncService := services.NewSyncService(db)
	importService := services.NewImportService(db)

	// Initialize API server
	server := api.NewServer(
		cfg,
		log,
		authService,
		noteService,
		labelService,
		syncService,
		importService,
	)

	// Create HTTP server
	httpServer := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      server.Router(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Info("starting server", "port", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server error", "error", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Fatal("server forced to shutdown", "error", err)
	}

	log.Info("server stopped")
}
