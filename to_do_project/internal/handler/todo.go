package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/a-h/templ"
	"github.com/labstack/echo/v4"

	"github.com/tejeshwarsingh/todo/internal/repository"
	"github.com/tejeshwarsingh/todo/templates/pages"
	tmpltodo "github.com/tejeshwarsingh/todo/templates/todo"
)

// maxTitleLen mirrors the CHECK constraint on todos.title. We enforce it in
// the handler so the user gets a 422 with a clear message instead of a 500
// when the DB rejects the row.
const maxTitleLen = 255

// TodoHandler wires HTTP endpoints for the todo resource. All persistence is
// delegated to TodoRepository — handlers translate requests into repository
// calls and templ components into HTTP responses.
type TodoHandler struct {
	repo   *repository.TodoRepository
	logger *slog.Logger
}

// NewTodoHandler builds a TodoHandler. The repo and logger must both be
// non-nil; the constructor doesn't assert this so consumers should pass real
// dependencies (we wire them in cmd/server/main.go).
func NewTodoHandler(repo *repository.TodoRepository, logger *slog.Logger) *TodoHandler {
	return &TodoHandler{repo: repo, logger: logger}
}

// Index serves GET / — the full todo page (layout + form + list).
//
// This is the only TodoHandler method that returns a full HTML document.
// All other methods return HTMX partials (single <li> or the #todo-list div).
func (h *TodoHandler) Index(c echo.Context) error {
	todos, err := h.repo.List(c.Request().Context())
	if err != nil {
		h.logger.Error("list todos failed", "err", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "could not load todos")
	}
	return render(c, http.StatusOK, pages.Index(todos))
}

// render writes a templ component as the response body with the given status
// code. Centralising this avoids repeating the templ-Echo glue in every
// handler method.
func render(c echo.Context, status int, component templ.Component) error {
	c.Response().Header().Set(echo.HeaderContentType, echo.MIMETextHTMLCharsetUTF8)
	c.Response().WriteHeader(status)
	return component.Render(c.Request().Context(), c.Response().Writer)
}

// Create serves POST /todos. On success it returns the re-rendered
// #todo-list partial (replaced via hx-swap="outerHTML"); on validation
// failure it returns HTTP 422 with the form partial including an error
// message, targeting the form via hx-retarget so HTMX swaps just the form.
func (h *TodoHandler) Create(c echo.Context) error {
	title := strings.TrimSpace(c.FormValue("title"))

	if msg, ok := validateTitle(title); !ok {
		h.logger.Warn("todo create validation failed", "title", title, "reason", msg)
		// HTMX-friendly error: tell the client to swap just the form so the
		// list isn't disturbed. The form re-renders with the user's input
		// and the error message visible above the input.
		c.Response().Header().Set("HX-Retarget", "#todo-create-form")
		c.Response().Header().Set("HX-Reswap", "outerHTML")
		return render(c, http.StatusUnprocessableEntity, pages.CreateForm(title, msg))
	}

	todo, err := h.repo.Create(c.Request().Context(), title)
	if err != nil {
		h.logger.Error("todo create failed", "err", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "could not create todo")
	}
	h.logger.Info("todo created", "id", todo.ID, "title", todo.Title)

	// Re-render the whole list so the new item appears in the correct
	// (newest-first) position. The form is reset client-side by
	// hx-on::after-request on the form element itself.
	return h.renderListPartial(c, http.StatusOK)
}

// Toggle serves PUT /todos/:id/toggle. Flips the completed flag and returns
// the re-rendered single <li> for that todo so HTMX can swap just that row.
// 404 if the id doesn't exist; HTMX leaves the DOM untouched in that case.
func (h *TodoHandler) Toggle(c echo.Context) error {
	id, err := parseIDParam(c)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid id")
	}

	todo, err := h.repo.Toggle(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			h.logger.Warn("todo toggle not found", "id", id)
			return echo.NewHTTPError(http.StatusNotFound, "todo not found")
		}
		h.logger.Error("todo toggle failed", "id", id, "err", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "could not toggle todo")
	}
	h.logger.Info("todo toggled", "id", todo.ID, "completed", todo.Completed)
	return render(c, http.StatusOK, tmpltodo.Item(todo))
}

// Delete serves DELETE /todos/:id. On success, normally it returns an empty
// 200 body and HTMX removes the <li> via hx-swap="outerHTML swap:300ms".
//
// Empty-state corner case (Option A in spec 006): when removing the last
// row leaves the table empty, we instead send the re-rendered #todo-list
// partial back with the HX-Retarget header pointing at #todo-list so HTMX
// swaps in the empty-state message in place of the now-empty <ul>.
func (h *TodoHandler) Delete(c echo.Context) error {
	id, err := parseIDParam(c)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid id")
	}

	if err := h.repo.Delete(c.Request().Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			h.logger.Warn("todo delete not found", "id", id)
			return echo.NewHTTPError(http.StatusNotFound, "todo not found")
		}
		h.logger.Error("todo delete failed", "id", id, "err", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "could not delete todo")
	}
	h.logger.Info("todo deleted", "id", id)

	// If the list is now empty, swap the #todo-list block so the empty-state
	// message appears. Otherwise return an empty body and let HTMX strip the
	// <li> from the DOM.
	count, err := h.repo.CountAll(c.Request().Context())
	if err != nil {
		// Non-fatal — the delete already happened. Log and fall back to
		// the empty-body path; the user will see the row fade out and the
		// (possibly empty) list will heal on the next full reload.
		h.logger.Error("todo delete count failed", "err", err)
		return c.NoContent(http.StatusOK)
	}
	if count == 0 {
		// HX-Retarget tells HTMX: ignore the hx-target the client sent
		// (closest <li>) and apply this response to #todo-list instead.
		c.Response().Header().Set("HX-Retarget", "#todo-list")
		c.Response().Header().Set("HX-Reswap", "outerHTML")
		return h.renderListPartial(c, http.StatusOK)
	}
	return c.NoContent(http.StatusOK)
}

// parseIDParam pulls the `:id` path parameter and parses it as int64.
// Centralised so Toggle and Delete share the same error path.
func parseIDParam(c echo.Context) (int64, error) {
	return strconv.ParseInt(c.Param("id"), 10, 64)
}

// validateTitle returns ("", true) for a valid title, or (errMsg, false)
// for a rejected one. The same rules are enforced by the DB CHECK constraint
// — duplicated here to give the user a precise message before round-tripping.
func validateTitle(title string) (string, bool) {
	if title == "" {
		return "Title cannot be empty.", false
	}
	if utf8.RuneCountInString(title) > maxTitleLen {
		return "Title must be 255 characters or fewer.", false
	}
	return "", true
}

// renderListPartial is used by Create and Delete when they need to send the
// re-rendered #todo-list block back to HTMX. Kept private to this package so
// callers route through the typed handler methods rather than this helper.
func (h *TodoHandler) renderListPartial(c echo.Context, status int) error {
	todos, err := h.repo.List(c.Request().Context())
	if err != nil {
		h.logger.Error("list todos failed", "err", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "could not load todos")
	}
	return render(c, status, tmpltodo.List(todos))
}
