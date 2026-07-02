// Command server is the entrypoint for the Portfolio_System Backend_API. It
// loads configuration from the environment, opens a PostgreSQL connection pool,
// builds the chi router, and runs an HTTP server with graceful shutdown.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/portfolio/portfolio-api/internal/auth"
	"github.com/portfolio/portfolio-api/internal/config"
	"github.com/portfolio/portfolio-api/internal/http/router"
	"github.com/portfolio/portfolio-api/internal/notify"
	"github.com/portfolio/portfolio-api/internal/repository"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func run() error {
	// Load a local .env file when present so the server can be started directly
	// (e.g. `go run ./cmd/server`) without exporting variables manually. Real
	// environment variables always take precedence over .env values.
	config.LoadDotEnv(".env")

	// Load configuration from the environment (Req 1.5).
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Open a PostgreSQL connection pool via pgxpool using DATABASE_URL.
	poolCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := repository.NewPool(poolCtx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	// Build the chi router (/api/v1 prefix + health check for scaffolding).
	jwtSvc := auth.NewJWTService(cfg.JWTSecret, cfg.JWTTTL)
	notifier := notify.NewSMTPNotifier(notify.SMTPConfig{
		Host:       cfg.SMTPHost,
		Port:       cfg.SMTPPort,
		Username:   cfg.SMTPUsername,
		Password:   cfg.SMTPPassword,
		From:       cfg.SMTPFrom,
		AdminEmail: cfg.AdminNotifyEmail,
	})
	handler := router.New(pool, jwtSvc, cfg.BlogEnabled, notifier, cfg.MediaStoragePath, cfg.MediaBaseURL, cfg.CORSAllowedOrigins)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Start the HTTP server in the background.
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("server: listening on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	// Wait for an interrupt signal or a fatal server error.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		return err
	case <-stop:
		log.Println("server: shutdown signal received")
	}

	// Graceful shutdown with a bounded timeout.
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}

	log.Println("server: stopped")
	return nil
}
