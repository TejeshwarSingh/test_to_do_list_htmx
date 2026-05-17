# Spec 005 — Toggle Todo Completion

## Goal
Let the user mark a todo as done (or undo it) with a single click on a checkbox.

## Background
Depends on Spec 003 (item rendered with a checkbox). This is the most frequent user action.

## User Stories
- As a user, I want to check a checkbox to mark a todo complete so I can track what I've done.
- As a user, I want to uncheck a completed todo so I can reopen it if I was wrong.

## Data Model Changes
None (the `completed` and `updated_at` columns already exist).

## Routes
| Method | Path                    | Handler                  | Description                                          |
|--------|-------------------------|--------------------------|------------------------------------------------------|
| PUT    | /todos/:id/toggle       | TodoHandler.Toggle       | Flips `completed`, returns updated item as partial   |

## Repository
```go
func (r *TodoRepository) Toggle(ctx context.Context, id int64) (model.Todo, error)
// UPDATE todos SET completed = NOT completed, updated_at = NOW()
// WHERE id = $1 RETURNING *
```

## UI Behaviour

### Frontend Stack
| Layer | Technology | Usage in this spec |
|-------|-----------|-------------------|
| Interactivity | [HTMX](https://htmx.org/) | `hx-put` on the checkbox, `hx-target="closest li"`, `hx-swap="outerHTML"` |
| Styling | [Tailwind CSS](https://tailwindcss.com/) | `line-through` / `no-underline` toggled by `completed` state on the title |
| Components | [Preline UI](https://preline.co/) | Checkbox styling within the list item |

- The checkbox in `item.templ` uses:
  - `hx-put="/todos/{id}/toggle"`
  - `hx-target="closest li"`
  - `hx-swap="outerHTML"`
- Server returns the re-rendered `item.templ` for just that row.
- The strikethrough class on the title toggles with `completed`.
- If the todo ID doesn't exist, return HTTP 404 (no partial — HTMX leaves the DOM unchanged).

### HTMX flow
```
User clicks checkbox
  → PUT /todos/42/toggle
    → flip completed flag
    → render templates/todo/item.templ
  ← 200 with single <li> HTML
HTMX swaps the clicked <li> in place
```

## Logging
- `slog.Info("todo toggled", "id", id, "completed", todo.Completed)` on success.
- `slog.Warn("todo toggle not found", "id", id)` on 404.
- `slog.Error("todo toggle failed", "id", id, "err", err)` on DB error (500).

## Acceptance Criteria
- [ ] Clicking the checkbox flips `completed` in the DB
- [ ] The row re-renders immediately with the new state (no full page reload)
- [ ] Title strikethrough appears/disappears consistently with `completed`
- [ ] `updated_at` is updated in the DB on each toggle
- [ ] PUT to a non-existent ID returns 404

## Out of Scope
- Bulk complete / uncomplete
- Undo with a toast notification
