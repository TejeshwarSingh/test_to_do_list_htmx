---
name: project-context
description: Two-level repo layout, Go module identity, tech stack, spec-driven workflow for the Go HTMX Todo List project
metadata:
  type: project
---

## Repository layout

- Repo root: `test_to_do_list_htmx/` — holds specs (`docs/specs/`), HTML docs (`docs/`), and CLAUDE.md
- Code root: `to_do_project/` — the Go module; ALL Go commands run from here

## Module identity

- Module path: `github.com/tejeshwarsingh/todo`
- Go version: 1.26.2 (declared in go.mod)
- Key direct dependencies: `echo/v4`, `a-h/templ v0.3.1020`, `pgx/v5 v5.9.2`, `godotenv v1.5.1`

## Architecture confirmed from source

- `cmd/server/main.go` — splits into `main()` (logger init) and `run(*slog.Logger) error` (everything else)
- `db.Open()` (not `db.New()`) — the function name in internal/db/db.go is `Open`, not `New`
- `repository.NewTodoRepository` — constructor returns `*TodoRepository`
- `handler.NewTodoHandler(repo, logger)` and `handler.NewHealthHandler(logger)` — both use constructors
- `handler.SlogRequestLogger(logger)` — the middleware function name
- `repository.ErrNotFound` — sentinel error for 404 mapping
- `repository.CountAll(ctx)` — used by Delete handler to detect empty-list case (not a List call)
- `validateTitle` uses `utf8.RuneCountInString` (not `len`) for correct Unicode handling

## HTMX patterns confirmed

- Create form: `hx-post="/todos"`, `hx-target="#todo-list"`, `hx-swap="outerHTML"`, `hx-on::after-request="if(event.detail.successful) this.reset()"`
- Toggle checkbox: `hx-put="/todos/{id}/toggle"`, `hx-target="closest li"`, `hx-swap="outerHTML"`
- Delete button: `hx-delete="/todos/{id}"`, `hx-target="closest li"`, `hx-swap="outerHTML swap:300ms"`, `hx-confirm="Delete this todo?"`
- Validation 422: handler sets `HX-Retarget: #todo-create-form` + returns `pages.CreateForm(title, msg)`
- Empty-state on delete: handler sets `HX-Retarget: #todo-list` + `HX-Reswap: outerHTML` + returns `todo.List([])`

## Podman compose credentials

- User: `todo`, Password: `todo`, DB: `todo`
- db service hostname (container-to-container): `db`
- Local port: `5432:5432`
- DATABASE_URL for local go run: `postgres://todo:todo@localhost:5432/todo?sslmode=disable`
- DATABASE_URL for app container: `postgres://todo:todo@db:5432/todo?sslmode=disable`

**Why:** Documented from actual source files to avoid inventing values in future conversations.
**How to apply:** When writing docs or answering questions about credentials, connection strings, or function names, use these confirmed values rather than the placeholder examples in project-setup.html.
