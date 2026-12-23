package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/malki-nabil/blog-api/internal/routing"
	"github.com/malki-nabil/blog-api/internal/service"
	"github.com/malki-nabil/blog-api/internal/storage"
)

func main () {
    if err := run(); err != nil {
        slog.Error("Server stopped", "error", err)
        os.Exit(1)
    }
}

func run() error {
    logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
    slog.SetDefault(logger)

    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()

    databaseURL := envOrDefault("DATABASE_URL", "postgres://naabil:blog@localhost:5432/blog_db?sslmode=disable")
    port := envOrDefault("PORT", ":8080")
    cookieSecure, err := strconv.ParseBool(envOrDefault("COOKIE_SECURE", "false"))
    if err != nil {
        return fmt.Errorf("Parse COOKIE_SECURE: %w", err)
    }


    startupCtx, cancelStartup := context.WithTimeout(ctx, 10 * time.Second)
    defer cancelStartup()

    store, err := storage.NewPostgres(startupCtx, databaseURL)
    if err != nil {
        return fmt.Errorf("Connect database: %w", err)
    }
    defer store.Close()

    if err := store.Migrate(startupCtx); err != nil {
        return fmt.Errorf("Migrate database: %w", err)
    }

    authService := service.NewAuthService(store)
    postService := service.NewPostService(store)
    handler := routing.NewRouter(authService, postService, cookieSecure, logger)

    server := &http.Server{
        Addr: port,
        Handler: handler,
        ReadHeaderTimeout: 5 * time.Second,
        ReadTimeout: 15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout: 60 * time.Second,
    }

    serverErrors := make(chan error, 1)
    go func() {
        logger.Info("Server listening", "Address", server.Addr)
        serverErrors <- server.ListenAndServe()
    }()

    select {
        case err := <-serverErrors:
            if errors.Is(err, http.ErrServerClosed) {
                return nil
            }
            return fmt.Errorf("Serve HTTP: %w", err)
        case <- ctx.Done():
    }

    logger.Info("Shutting down server")
    shutdownContext, cancelShutDown := context.WithTimeout(context.Background(), 10 * time.Second)
    defer cancelShutDown()

    if err := server.Shutdown(shutdownContext); err != nil {
        return fmt.Errorf("Shutdown server: %w", err)
    }

    return nil
}

func envOrDefault(key string, fallback string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return fallback
}
