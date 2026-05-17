# Spec 002 — Todo Data Model & Database Migration

## Goal
Define the canonical `todos` table and the Go struct that mirrors it, so all future specs share a single source of truth.

## Background
Depends on Spec 001 (DB connection exists). All CRUD specs (003–006) depend on this.

## User Stories
- As a developer, I want a versioned migration I can run (and roll back) so the schema is reproducible across environments.

## Data Model Changes

### Migration file: `migrations/20240101000000_create_todos.sql`

```sql
-- +goose Up
CREATE TABLE todos (
    id         BIGSERIAL PRIMARY KEY,
    title      TEXT        NOT NULL CHECK (char_length(title) BETWEEN 1 AND 255),
    completed  BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE todos;
```

### Go struct: `internal/model/todo.go`

```go
type Todo struct {
    ID        int64
    Title     string
    Completed bool
    CreatedAt time.Time
    UpdatedAt time.Time
}
```

## Routes
None — this spec is schema only.

## UI Behaviour
None.

## Acceptance Criteria
- [ ] `goose -dir migrations postgres "$DATABASE_URL" up` creates the `todos` table
- [ ] `goose -dir migrations postgres "$DATABASE_URL" down` drops it cleanly
- [ ] The Go struct fields map 1-to-1 with the table columns
- [ ] Migration is idempotent (running `up` twice does not error)

## Out of Scope
- Indexes beyond the primary key (add in a later migration if needed)
- Soft deletes, tags, priorities, due dates
