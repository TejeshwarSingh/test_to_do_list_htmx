# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

A spec-driven CRUD Todo List application built for learning purposes. Development proceeds step-by-step with specs documented before code is written.

## Tech Stack

- **Backend**: Go, [Echo](https://echo.labstack.com/) web framework, [a-h/templ](https://templ.guide/) for type-safe HTML templates
- **Frontend**: [HTMX](https://htmx.org/), [Tailwind CSS](https://tailwindcss.com/), [Preline UI](https://preline.co/)
- **Database**: PostgreSQL, [Goose](https://github.com/pressly/goose) for migrations
- **Container**: Podman

## Repository Layout

All application code lives under `to_do_project/`. Specs and supporting docs are in the parent repo root.

```
.                           ← repo root (specs, CLAUDE.md, docs/)
└── to_do_project/          ← all Go code lives here
    ├── cmd/server/         # main.go entrypoint
    ├── internal/
    │   ├── handler/        # Echo HTTP handlers
    │   ├── model/          # domain types
    │   ├── repository/     # database access (postgres)
    │   └── service/        # business logic
    ├── templates/          # templ components (.templ files)
    ├── migrations/         # Goose SQL migration files
    ├── static/             # compiled CSS, JS assets
    └── podman/             # container and compose config
```

## Development Commands

> All commands below must be run from inside `to_do_project/`. Commands will be updated here as the project is scaffolded.

### Expected workflow (once bootstrapped)

```bash
# Generate templ components
templ generate

# Run database migrations
goose -dir migrations postgres "$DATABASE_URL" up

# Run the dev server
go run ./cmd/server

# Build
go build -o bin/server ./cmd/server

# Run tests
go test ./...

# Run a single test
go test ./internal/handler/... -run TestTodoCreate

# Lint
golangci-lint run
```

### Podman

```bash
# Build and start all services
podman-compose up --build

# Run only the database
podman-compose up -d db
```

## Spec-Driven Development

Specs live in `docs/specs/` and are implemented in order (see `docs/specs/README.md` for the index and current status). Each spec must be fully read before writing any code.

Implementation order per spec:
1. Run the Goose migration (if any)
2. Add/update `internal/model/` struct
3. Implement `internal/repository/` method
4. Implement `internal/service/` logic (if needed)
5. Write `internal/handler/` and wire the Echo route
6. Write/regenerate templ components (`templ generate`)
7. Verify all acceptance criteria in the browser

## Key Conventions

- templ files live alongside their handler in `templates/` and must be regenerated with `templ generate` after any `.templ` change.
- HTMX partials are served by dedicated handler methods that return only the relevant templ fragment (not the full page).
- Goose migration filenames use the format `YYYYMMDDHHMMSS_description.sql`.
- Environment config (DB URL, port, etc.) is loaded from a `.env` file via `godotenv` or equivalent.

### Logging

Use `log/slog` (stdlib) throughout — no third-party logging package.

```go
// Initialise once in main, then inject *slog.Logger via constructors
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
slog.SetDefault(logger)
```

- Always pass the error as a structured attribute: `slog.Error("msg", "err", err)` — never interpolate it into the message string.
- Info-level for successful mutations (`"todo created"`, `"todo deleted"`), Warn for expected 404s, Error for unexpected DB failures.
- No `fmt.Println` or `log.Print` in handler/service/repository code.
