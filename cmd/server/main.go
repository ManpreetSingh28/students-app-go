package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	config "github.com/go-learning/students-api/internal/config"
	"github.com/go-learning/students-api/internal/routes"

	// "github.com/go-learning/students-api/internal/storage/sqlite"
	"github.com/go-learning/students-api/internal/storage/postgres"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// // Database setup - SQLite
	// storage, err := sqlite.New(cfg)
	// if err != nil {
	// 	log.Fatalf("Error setting up database: %s", err.Error())
	// }

	// Database setup - PostgreSQL
	storage, err := postgres.New(cfg)
	if err != nil {
		log.Fatalf("Error setting up database: %s", err.Error())
	}

	// // Ensure migrations
	// if err := sqlite.EnsureMigrations(cfg.MigrationsDir); err != nil {
	// 	log.Fatalf("Error ensuring migrations: %s", err.Error())
	// }

	// // Running migrations
	// if err := sqlite.RunMigrations(cfg.StoragePath, cfg.MigrationsDir); err != nil {
	// 	log.Fatalf("Error running migrations: %s", err.Error())
	// }

	// setup Router
	router := http.NewServeMux()

	// // setup handlers
	// router.HandleFunc("POST /api/student", student.Create(storage))
	// router.HandleFunc("GET /api/student/{id}", student.GetById(storage))
	// router.HandleFunc("GET /api/student", student.GetAll(storage))

	routes.SetupRoutes(router, storage)

	// Setup server
	server := http.Server{
		Addr:    cfg.HTTPServer.Address,
		Handler: router,
	}

	// Start server
	slog.Info("Server is running at", slog.String("host", cfg.HTTPServer.Host), slog.Int("port", cfg.HTTPServer.Port))

	// done := make(chan os.Signal, 1)
	// signal.Notify(done, os.Interrupt, syscall.SIGTERM)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Error starting server", slog.String("error", err.Error()))
		}
	}()

	// <-done
	<-ctx.Done()

	slog.Info("Shutdown signal received, shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Graceful shutdown failed", slog.String("error", err.Error()))
	} else {
		slog.Info("Server exited gracefully")
	}
}
