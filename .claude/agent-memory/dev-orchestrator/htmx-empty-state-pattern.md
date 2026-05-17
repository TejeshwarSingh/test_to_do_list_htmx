---
name: htmx-empty-state-pattern
description: Delete handler uses HX-Retarget + HX-Reswap headers to swap #todo-list when the last row is removed (Option A from spec 006).
metadata:
  type: project
---

`TodoHandler.Delete` normally returns 200 with an empty body so HTMX strips the `<li>` via `hx-swap="outerHTML swap:300ms"`. When deleting the last row, it instead:

1. Calls `repo.CountAll` after a successful delete.
2. If count == 0, sets headers `HX-Retarget: #todo-list` and `HX-Reswap: outerHTML`.
3. Renders the full `todo.List` partial — which is the empty-state copy when the slice is empty.

**Why:** Spec 006 explicitly calls this out as Option A vs Option B (kept hidden empty-state div). Option A is the chosen pattern in this project — simpler than maintaining a hidden DOM node.

**How to apply:** Any future mutation that can leave the table empty should use the same `HX-Retarget` trick rather than introducing a hidden empty-state node. The `renderListPartial` helper on `TodoHandler` exists for exactly this kind of "re-render the whole list" response. The list-partial outer element keeps the `id="todo-list"` anchor across both states (populated `<ul>` and empty `<p>`) so the swap target is always valid. See [[templ-render-helper]].
