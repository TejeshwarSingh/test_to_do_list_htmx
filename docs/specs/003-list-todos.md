# Spec 003 — List Todos (Read)

## Goal
Show the user all their todos on a single page, newest first.

## Background
Depends on Spec 002 (table exists). This is the landing page of the app — all other features are accessed from here.

## User Stories
- As a user, I want to see all my todos when I open the app so I know what I need to do.
- As a user, I want to see which todos are completed so I can track my progress.

## Data Model Changes
None.

## Routes
| Method | Path | Handler              | Description                                      |
|--------|------|----------------------|--------------------------------------------------|
| GET    | /    | TodoHandler.Index    | Full-page render of the todo list                |

## Repository
```go
// internal/repository/todo_repo.go
func (r *TodoRepository) List(ctx context.Context) ([]model.Todo, error)
// SELECT * FROM todos ORDER BY created_at DESC
```

## UI Behaviour

### Frontend Stack
| Layer | Technology | Usage in this spec |
|-------|-----------|-------------------|
| Interactivity | [HTMX](https://htmx.org/) | Powers all subsequent partial swaps; no HTMX attributes on this read-only list page itself |
| Styling | [Tailwind CSS](https://tailwindcss.com/) | Layout, spacing, `line-through` for completed items, responsive breakpoints |
| Components | [Preline UI](https://preline.co/) | Card/list component patterns for the todo list container |

- Full page renders the base layout with a list of todo items.
- Each item shows: checkbox (completed state) + title + delete button.
- Completed items have their title visually struck-through (Tailwind `line-through`).
- Empty state: friendly message "No todos yet. Add one above!"
- The add-todo form (Spec 004) lives at the top of this page.

### templ components
| File | Purpose |
|------|---------|
| `templates/pages/index.templ` | Full page — calls base layout, embeds todo list |
| `templates/todo/list.templ`   | `<ul>` of todo items (also used as HTMX partial) |
| `templates/todo/item.templ`   | Single `<li>` row                                |

## Logging
- `slog.Error("list todos failed", "err", err)` if the repository query fails (handler returns 500).
- No info-level log needed for a plain read — the slog request middleware already records the GET.

## Acceptance Criteria
- [ ] `GET /` returns HTTP 200
- [ ] All todos from the DB are rendered, newest first
- [ ] Completed todos show a strikethrough title
- [ ] Empty state message shown when table is empty
- [ ] Page is responsive (Tailwind, Preline card layout)

## Out of Scope
- Pagination or filtering
- Search
