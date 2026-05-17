// Command server is the HTTP entrypoint for the todo application.
//
// Startup order:
//  1. Initialise the structured (slog/JSON) logger and install it as default.
//  2. Load config (env vars + optional .env).
//  3. Open the Postgres pool and Ping it — fail fast if either errors.
//  4. Build the Echo router, install request-logging middleware, register routes.
//  5. ListenAndServe on the configured port.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/tejeshwarsingh/todo/internal/config"
	"github.com/tejeshwarsingh/todo/internal/db"
	"github.com/tejeshwarsingh/todo/internal/handler"
	"github.com/tejeshwarsingh/todo/internal/repository"
)

func main() {
	// 1. Structured JSON logger — install as default so libraries that call
	// slog.Default() pick it up without extra wiring.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("server fatal", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	// 2. Configuration.
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// 3. Database. Bound the startup attempt so a stuck DNS lookup or
	// firewall drop doesn't hang the process forever.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	logger.Info("database connected")

	// 4. Router.
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	// Replace Echo's default logger with our slog-backed middleware.
	e.Use(handler.SlogRequestLogger(logger))

	// Health endpoint.
	health := handler.NewHealthHandler(logger)
	e.GET("/health", health.Check)

	// Todo endpoints. The repository is owned by the handler — both have
	// pool/logger injected so tests can swap in fakes later.
	todoRepo := repository.NewTodoRepository(pool)
	todoHandler := handler.NewTodoHandler(todoRepo, logger)
	e.GET("/", todoHandler.Index)
	e.POST("/todos", todoHandler.Create)
	e.PUT("/todos/:id/toggle", todoHandler.Toggle)
	e.DELETE("/todos/:id", todoHandler.Delete)

	// 5. Serve.
	addr := ":" + cfg.Port
	logger.Info("server starting", "addr", addr)
	if err := e.Start(addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
