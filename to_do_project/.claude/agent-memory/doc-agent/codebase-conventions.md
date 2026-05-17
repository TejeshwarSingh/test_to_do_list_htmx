---
name: codebase-conventions
description: Confirmed function names, type names, and architectural decisions from actual source code — avoids inventing details in docs
metadata:
  type: project
---

## Function names confirmed from source (as of 2026-05-16)

| Package | Function / Type | File |
|---------|----------------|------|
| `db` | `Open(ctx, url)` | `internal/db/db.go` |
| `config` | `Load()` | `internal/config/config.go` |
| `config` | `ErrMissingDatabaseURL` | `internal/config/config.go` |
| `repository` | `NewTodoRepository(pool)` | `internal/repository/todo_repo.go` |
| `repository` | `ErrNotFound` | `internal/repository/todo_repo.go` |
| `repository` | `CountAll(ctx)` | `internal/repository/todo_repo.go` |
| `handler` | `NewTodoHandler(repo, logger)` | `internal/handler/todo.go` |
| `handler` | `NewHealthHandler(logger)` | `internal/handler/health.go` |
| `handler` | `SlogRequestLogger(logger)` | `internal/handler/middleware.go` |
| `pages` | `Index(todos)` | `templates/pages/index.templ` |
| `pages` | `CreateForm(currentTitle, errMsg)` | `templates/pages/index.templ` |
| `todo` | `List(todos)` | `templates/todo/list.templ` |
| `todo` | `Item(t)` | `templates/todo/item.templ` |
| `layout` | `Base(title)` | `templates/layout/base.templ` |

## Key architectural decisions

- `main()` only initialises the logger and calls `run(*slog.Logger) error`. All startup logic is in `run()` so it can return a clean error.
- Handlers use `echo.NewHTTPError(status, msg)` for error responses (not `c.String(status, msg)`) — Echo's error handler then formats them consistently.
- The `render(c, status, component)` helper in `todo.go` sets Content-Type before writing the templ component — used by all handler methods.
- `CreateForm` lives in `pages/index.templ` (not `todo/list.templ`) deliberately — `list.templ` is also the HTMX partial for POST /todos, so the form cannot live inside it or it would be duplicated.
- `todo.List` wraps items in `<div id="todo-list">` (a div, not a ul) — the ul is inside it.
- Each `<li>` has `id="todo-{id}"` set by `item.templ` for stable DOM targeting.
- Delete handler calls `CountAll` (not `List`) to check remaining count — avoids fetching all rows just to count them.

## templ component import aliases

In `handler/todo.go`, the `templates/todo` package is imported as `tmpltodo` to avoid collision with the `model.Todo` type name:
```go
tmpltodo "github.com/tejeshwarsingh/todo/templates/todo"
```

**How to apply:** When writing docs that mention specific function or type names, cross-reference this list rather than guessing from the project-setup.html examples (which used a different module path `github.com/yourusername/todo-htmx`).
