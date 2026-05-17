---
name: project-architecture
description: Key architectural facts for the Go+HTMX todo list — directory layout, spec-driven workflow, layer responsibilities, and naming conventions
metadata:
  type: project
---

## Directory layout

```
cmd/server/         main.go — loads config, wires Echo, starts server
internal/config/    reads PORT and DATABASE_URL from env
internal/db/        opens and pings pgxpool connection
internal/handler/   Echo HTTP handlers (health.go, todo.go)
internal/model/     domain structs (todo.go)
internal/repository/  raw SQL via pgx (todo_repo.go)
internal/service/   business logic (thin or absent in current specs)
templates/layout/   base.templ — HTML shell with HTMX/Tailwind/Preline CDN links
templates/pages/    index.templ — full-page renders
templates/todo/     list.templ, item.templ — partials and full list
migrations/         Goose SQL files (YYYYMMDDHHMMSS_description.sql)
static/             compiled assets (empty during dev)
podman/             Containerfile, compose.yml
docs/specs/         spec markdown files (000–006 so far)
docs/               project-setup.html — browser-readable setup guide
```

## Spec-driven workflow order (per spec)

1. Run Goose migration
2. Update `internal/model/` struct
3. Implement `internal/repository/` method
4. Implement `internal/service/` logic (if needed)
5. Write `internal/handler/` and wire Echo route
6. Write/regenerate templ components (`templ generate`)
7. Verify all acceptance criteria in the browser

## Key conventions

- Goose filenames: `YYYYMMDDHHMMSS_description.sql`
- HTMX partials: dedicated handler methods returning only the relevant templ fragment
- No ORM — raw SQL with pgx
- No bundler — HTMX, Tailwind, Preline loaded via CDN in base.templ
- `templ generate` must run after every `.templ` change (produces `*_templ.go`)
- Config loaded from `.env` via `godotenv`; app exits fast if `DATABASE_URL` missing

## Implemented specs (as of initial documentation)

| # | Spec | Status |
|---|------|--------|
| 001 | Project Setup & Scaffolding | Planned |
| 002 | Data Model & Migration | Planned |
| 003 | List Todos | Planned |
| 004 | Create Todo | Planned |
| 005 | Toggle Completion | Planned |
| 006 | Delete Todo | Planned |

**Why:** Spec statuses not yet set — no implementation files exist in the repo as of this session. Only docs exist.

**How to apply:** When reading the repo state, check `internal/` and `cmd/` for actual Go files before updating spec statuses.
