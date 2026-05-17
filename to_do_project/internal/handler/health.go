package handler

import (
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
)

// HealthHandler responds to liveness probes with a plain "ok" body.
//
// It is intentionally dependency-free: a successful response means the HTTP
// server is up. Database connectivity is checked separately at startup so the
// process fails fast if it cannot reach Postgres.
type HealthHandler struct {
	logger *slog.Logger
}

// NewHealthHandler constructs a HealthHandler. The logger is retained for
// future use (e.g. logging probe failures); none are emitted today.
func NewHealthHandler(logger *slog.Logger) *HealthHandler {
	return &HealthHandler{logger: logger}
}

// Check serves GET /health.
func (h *HealthHandler) Check(c echo.Context) error {
	return c.String(http.StatusOK, "ok")
}
