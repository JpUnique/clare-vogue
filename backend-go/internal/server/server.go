package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	authservice "github.com/jpunique/clare-vogue/backend/pkg/auth/service"
	"github.com/jpunique/clare-vogue/backend/pkg/config"
	"github.com/jpunique/clare-vogue/backend/pkg/database"
)

// Run starts the server and handles graceful shutdown.
func Run() error {
	// Load configuration from .env
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Initialize database connection with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.New(
		ctx,
		cfg.DatabaseURL,
		cfg.DatabasePoolMax,
		time.Duration(cfg.DatabaseConnectionTimeout)*time.Millisecond,
	)
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer db.Close()

	// Run database migrations
	if err := db.RunMigrations(context.Background()); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}
	log.Println("Database migrations completed successfully")

	// Check database health
	if err := db.Health(context.Background()); err != nil {
		return fmt.Errorf("database health check failed: %w", err)
	}
	log.Println("Database health check passed")

	// Initialize session service for JWT and cookie management
	sessionService := authservice.NewSessionService(
		cfg.JWTAccessSecret,
		cfg.JWTRefreshSecret,
		cfg.IsProduction(),
	)

	// Create and configure Gin engine
	engine := newEngine(cfg, db, sessionService)

	// Create HTTP server with timeouts
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      engine,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server listening on port %d", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for shutdown signal (Ctrl+C, SIGTERM)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server shutdown error: %w", err)
	}

	log.Println("Server stopped")
	return nil
}
