# Spec 001 — Project Setup & Scaffolding

## Goal
Bootstrap a runnable Go project with all dependencies wired so every subsequent spec starts from a working baseline.

## Background
All other specs depend on this. Nothing is implemented here beyond "the server starts and the DB connects."

## User Stories
- As a developer, I want a single command to start the full stack locally so I can develop without manual setup.

## Data Model Changes
None. The database connection is verified but no tables are created yet.

## Routes
| Method | Path      | Handler        | Description              |
|--------|-----------|----------------|--------------------------|
| GET    | /health   | HealthHandler  | Returns 200 OK + "ok"   |

## Project Structure to Create
```
.
├── cmd/server/main.go          # entrypoint: loads config, wires Echo, starts server
├── internal/
│   ├── config/config.go        # reads env vars (PORT, DATABASE_URL)
│   ├── db/db.go                # opens and pings postgres connection pool (pgx)
│   └── handler/health.go       # GET /health
├── templates/
│   └── layout/base.templ       # base HTML shell (html, head, body, Tailwind CDN, HTMX CDN)
├── migrations/                 # empty — Goose will manage this
├── static/                     # empty — compiled assets land here
├── podman/
│   ├── Containerfile           # multi-stage Go build
│   └── compose.yml             # app + postgres services
├── .env.example                # PORT=8080, DATABASE_URL=postgres://...
├── go.mod
└── go.sum
```

## Key Dependencies (go.mod)
```
github.com/labstack/echo/v4
github.com/a-h/templ
github.com/jackc/pgx/v5
github.com/pressly/goose/v3
github.com/joho/godotenv
```

## Logging
Use the standard library `log/slog` package — no third-party logging dependency needed.

```go
// cmd/server/main.go — initialise once at startup
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
    Level: slog.LevelInfo,
}))
slog.SetDefault(logger)
```

- **Format**: JSON (`slog.NewJSONHandler`) so logs are machine-readable in production.
- **Usage pattern**: pass `*slog.Logger` into handlers/services via constructor injection; use `slog.Default()` only in `main`.
- **Echo request logging**: replace Echo's default logger with a thin middleware that calls `slog.Info("request", ...)` with method, path, status, and latency fields.
- **Error logging**: `slog.Error("msg", "err", err)` — always include the error as a structured attribute, not in the message string.

## Podman Compose Services
- **db**: `postgres:16-alpine`, port 5432, named volume for data, healthcheck via `pg_isready`
- **app**: built from `podman/Containerfile`, depends on db being healthy, env from `.env`

## UI Behaviour
No UI yet. `GET /health` returns plain text "ok".

### Frontend Stack (wired in `templates/layout/base.templ`)
| Layer | Technology | How it's loaded |
|-------|-----------|-----------------|
| Interactivity | [HTMX](https://htmx.org/) v2 | CDN `<script>` in `<head>` |
| Styling | [Tailwind CSS](https://tailwindcss.com/) v3 | CDN `<script>` in `<head>` |
| Components | [Preline UI](https://preline.co/) v2 | CDN `<script>` after Tailwind |

All three are loaded via CDN in the base layout for simplicity during development. No bundler is needed.

## Acceptance Criteria
- [ ] `go build ./cmd/server` succeeds with no errors
- [ ] `podman-compose up` starts both services without error
- [ ] `GET /health` returns HTTP 200 with body "ok"
- [ ] App fails fast with a clear error message if `DATABASE_URL` is missing or DB is unreachable
- [ ] `templ generate` runs without errors (even on an empty template)
- [ ] Server startup and each HTTP request produce structured JSON log lines via `slog`

## Out of Scope
- Auth, sessions, middleware beyond request logging
- Any todo domain logic
