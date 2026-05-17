# Spec 004 — Create Todo

## Goal
Let the user add a new todo item without a full page reload.

## Background
Depends on Spec 003 (list page exists). The form lives at the top of the index page.

## User Stories
- As a user, I want to type a title and press Enter (or click Add) to create a todo so I can quickly capture tasks.

## Data Model Changes
None.

## Routes
| Method | Path    | Handler             | Description                                          |
|--------|---------|---------------------|------------------------------------------------------|
| POST   | /todos  | TodoHandler.Create  | Inserts a new todo, returns updated list as partial  |

## Repository
```go
func (r *TodoRepository) Create(ctx context.Context, title string) (model.Todo, error)
// INSERT INTO todos (title) VALUES ($1) RETURNING *
```

## UI Behaviour

### Frontend Stack
| Layer | Technology | Usage in this spec |
|-------|-----------|-------------------|
| Interactivity | [HTMX](https://htmx.org/) | `hx-post`, `hx-target`, `hx-swap` on the form; `hx-on::after-request` to reset input |
| Styling | [Tailwind CSS](https://tailwindcss.com/) | Form input and button styling, error message colour (`text-red-500`) |
| Components | [Preline UI](https://preline.co/) | Input and button component classes |

- The form has a single text `<input>` and an "Add" button.
- `hx-post="/todos"` on the `<form>`, `hx-target="#todo-list"`, `hx-swap="outerHTML"`.
- On success the server returns the re-rendered `list.templ` partial which replaces `#todo-list` in place.
- The input is cleared after submission (`hx-on::after-request="this.reset()"` on the form).
- Validation: title must not be empty. If empty, return HTTP 422 with an inline error message (same partial, error visible above the input).
- No JS beyond HTMX.

### HTMX flow
```
User submits form
  → POST /todos
    → insert row
    → render templates/todo/list.templ
  ← 200 with list HTML
HTMX swaps #todo-list with new HTML
Form resets
```

## Logging
- `slog.Info("todo created", "id", todo.ID, "title", todo.Title)` on success.
- `slog.Warn("todo create validation failed", "title", title)` on 422.
- `slog.Error("todo create failed", "err", err)` on DB error (500).

## Acceptance Criteria
- [ ] Submitting a valid title inserts a row and the new todo appears at the top of the list without a page reload
- [ ] Submitting an empty title returns 422 and shows an error; no row is inserted
- [ ] Title longer than 255 characters returns 422 with validation error
- [ ] Input is cleared after successful submission

## Out of Scope
- Multi-field creation (due date, priority)
- Optimistic UI updates
