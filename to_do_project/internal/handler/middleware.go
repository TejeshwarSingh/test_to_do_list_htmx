package handler

import (
	"log/slog"
	"time"

	"github.com/labstack/echo/v4"
)

// SlogRequestLogger replaces Echo's built-in request logger with one that
// emits a single structured `slog.Info("request", ...)` line per request.
//
// Fields logged:
//   - method:  HTTP verb
//   - path:    request URI (path + query)
//   - status:  response status code
//   - latency: server-side processing time
//   - remote:  client IP (RemoteAddr after Echo strips X-Forwarded-For)
//
// Errors returned by downstream handlers are still propagated; the logger
// records the status code Echo assigned in response to them.
func SlogRequestLogger(logger *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)
			// If the handler returned an error, Echo's error handler will set
			// the response status before this middleware sees it. Log whatever
			// status ends up on the response.
			status := c.Response().Status
			logger.Info("request",
				"method", c.Request().Method,
				"path", c.Request().RequestURI,
				"status", status,
				"latency", time.Since(start).String(),
				"remote", c.RealIP(),
			)
			return err
		}
	}
}
