# Spec 006 — Delete Todo

## Goal
Let the user permanently remove a todo item from the list.

## Background
Depends on Spec 003 (delete button rendered in each row).

## User Stories
- As a user, I want to delete a todo so my list stays clean.

## Data Model Changes
None.

## Routes
| Method | Path           | Handler             | Description                                      |
|--------|----------------|---------------------|--------------------------------------------------|
| DELETE | /todos/:id     | TodoHandler.Delete  | Deletes the row, returns empty 200 to HTMX       |

## Repository
```go
func (r *TodoRepository) Delete(ctx context.Context, id int64) error
// DELETE FROM todos WHERE id = $1
```

## UI Behaviour

### Frontend Stack
| Layer | Technology | Usage in this spec |
|-------|-----------|-------------------|
| Interactivity | [HTMX](https://htmx.org/) | `hx-delete`, `hx-target="closest li"`, `hx-swap="outerHTML swap:300ms"`, optional `hx-confirm` |
| Styling | [Tailwind CSS](https://tailwindcss.com/) | Fade-out transition classes applied during the `swap:300ms` removal window |
| Components | [Preline UI](https://preline.co/) | Delete button styling (danger/destructive variant) |

- The delete button in `item.templ` uses:
  - `hx-delete="/todos/{id}"`
  - `hx-target="closest li"`
  - `hx-swap="outerHTML swap:300ms"`  ← fade-out via Tailwind transition before removal
  - `hx-confirm="Delete this todo?"` (optional browser confirm dialog)
- Server responds with HTTP 200 and an **empty body** — HTMX removes the `<li>` from the DOM.
- If the todo doesn't exist, return 404 (HTMX leaves DOM unchanged).

### HTMX flow
```
User clicks Delete (confirms if hx-confirm used)
  → DELETE /todos/42
    → DELETE FROM todos WHERE id = 42
  ← 200 empty body
HTMX removes the <li> from the DOM
```

## Logging
- `slog.Info("todo deleted", "id", id)` on success.
- `slog.Warn("todo delete not found", "id", id)` on 404.
- `slog.Error("todo delete failed", "id", id, "err", err)` on DB error (500).

## Acceptance Criteria
- [ ] Clicking Delete removes the row from the DB and from the DOM without a page reload
- [ ] Deleting a non-existent ID returns 404 and does not crash
- [ ] After deletion, if the list is now empty, the empty-state message appears (re-render list partial or handle via HTMX `hx-swap-oob`)

## Handling the Empty-State After Last Delete
When the last item is deleted, the `#todo-list` element must show the empty-state message. Options:
- **Option A (simpler):** The delete handler checks if the list is now empty; if so, returns the full `list.templ` partial as an out-of-band swap (`HX-Retarget: #todo-list`).
- **Option B:** Keep the empty-state `<div>` in the DOM, hidden with `hidden` class, toggled by HTMX CSS transitions.

Implement Option A unless the complexity proves higher than expected.

## Out of Scope
- Soft delete / trash / undo
- Bulk delete
